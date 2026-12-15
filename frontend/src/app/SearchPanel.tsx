'use client';

import Link from 'next/link';
import { FormEvent, useEffect, useState } from 'react';
import {
  cacheLookupResultIfRed,
  getOfflineSyncStatus,
  lookupOffline,
  syncHighRiskEntities,
} from '../lib/offline/sync';

type RiskLevel = 'GREEN' | 'YELLOW' | 'RED';
type LookupResult = {
  found: boolean;
  entityType: 'BANK_ACCOUNT' | 'EWALLET' | 'PHONE_WA' | 'URL_DOMAIN';
  normalizedValue: string;
  providerCode?: string;
  riskLevel: RiskLevel;
  verifiedReportCount: number;
  totalLossReported: number;
  scamCategories: string[];
  lastReportedAt: string | null;
  threatCheck?: {
    status: 'NOT_CONFIGURED' | 'NO_KNOWN_THREAT' | 'KNOWN_THREAT' | 'UNAVAILABLE';
    provider?: string;
    threatTypes: string[];
    checkedAt: string | null;
  };
  offline?: boolean;
  syncedAt?: string | null;
};

const riskCopy: Record<RiskLevel, { title: string; detail: string; icon: string }> = {
  RED: { title: 'Waspada, terindikasi penipuan', detail: 'Laporan telah memenuhi proses verifikasi CekAman. Jangan lanjutkan transaksi sebelum memeriksa bukti dan menghubungi kanal resmi.', icon: '!' },
  YELLOW: { title: 'Belum ada data terverifikasi', detail: 'Informasi belum cukup untuk menilai entitas ini. Tetap waspada dan gunakan metode pembayaran yang memberi perlindungan.', icon: '?' },
  GREEN: { title: 'Terverifikasi di CekAman', detail: 'Status terverifikasi di CekAman. Ini bukan jaminan bahwa transaksi selalu aman.', icon: '✓' },
};

const entityLabels: Record<LookupResult['entityType'], string> = {
  BANK_ACCOUNT: 'Rekening bank',
  EWALLET: 'E-wallet',
  PHONE_WA: 'Nomor telepon / WhatsApp',
  URL_DOMAIN: 'Domain / tautan',
};

function formatSyncTime(iso: string | null | undefined): string {
  if (!iso) return 'belum pernah disinkronkan';
  const parsed = new Date(iso);
  if (Number.isNaN(parsed.getTime())) return 'tidak diketahui';
  return new Intl.DateTimeFormat('id-ID', {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(parsed);
}

export default function SearchPanel() {
  const [query, setQuery] = useState('');
  const [result, setResult] = useState<LookupResult | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [pasteMessage, setPasteMessage] = useState('');
  const [isOnline, setIsOnline] = useState(true);
  const [syncing, setSyncing] = useState(false);
  const [syncStatus, setSyncStatus] = useState<{ lastSyncedAt: string | null; count: number }>({
    lastSyncedAt: null,
    count: 0,
  });
  const [shareMessage, setShareMessage] = useState('');

  async function runSync() {
    if (typeof navigator !== 'undefined' && !navigator.onLine) return;
    setSyncing(true);
    try {
      const next = await syncHighRiskEntities();
      setSyncStatus(next);
    } catch {
      // Keep existing offline snapshot if background sync fails.
    } finally {
      setSyncing(false);
    }
  }

  useEffect(() => {
    setIsOnline(typeof navigator === 'undefined' ? true : navigator.onLine);
    void getOfflineSyncStatus().then(setSyncStatus).catch(() => {});
    if (typeof navigator === 'undefined' || navigator.onLine) {
      void runSync();
    }

    function handleOnline() {
      setIsOnline(true);
      void runSync();
    }
    function handleOffline() {
      setIsOnline(false);
    }

    window.addEventListener('online', handleOnline);
    window.addEventListener('offline', handleOffline);
    return () => {
      window.removeEventListener('online', handleOnline);
      window.removeEventListener('offline', handleOffline);
    };
  }, []);

  async function pasteFromClipboard() {
    setPasteMessage('');
    try {
      const pasted = await navigator.clipboard.readText();
      if (!pasted.trim()) {
        setPasteMessage('Papan klip kosong.');
        return;
      }
      setQuery(pasted.trim());
      setResult(null);
      setError('');
    } catch {
      setPasteMessage('Izinkan akses papan klip di browser, lalu coba lagi.');
    }
  }

  async function fallbackToOffline(value: string) {
    const offlineResult = await lookupOffline(value);
    if (!offlineResult) {
      throw new Error('Format nomor rekening, telepon, e-wallet, atau domain tidak valid.');
    }
    setResult(offlineResult);
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const value = query.trim();
    if (!value) return;

    setLoading(true);
    setError('');
    setPasteMessage('');
    setShareMessage('');
    setResult(null);

    try {
      if (typeof navigator !== 'undefined' && !navigator.onLine) {
        await fallbackToOffline(value);
        return;
      }

      const controller = new AbortController();
      const timeoutId = window.setTimeout(() => controller.abort(), 4500);
      try {
        const response = await fetch(`/api/v1/lookup?q=${encodeURIComponent(value)}`, {
          headers: { Accept: 'application/json' },
          cache: 'no-store',
          signal: controller.signal,
        });
        if (!response.ok) {
          if (response.status >= 500) {
            await fallbackToOffline(value);
            return;
          }
          if (response.status === 400) {
            throw new Error('Masukkan nomor rekening, nomor HP Indonesia, e-wallet, atau domain yang valid.');
          }
          throw new Error(
            response.status === 429
              ? 'Terlalu banyak pencarian. Tunggu sebentar lalu coba lagi.'
              : 'Pencarian belum dapat dilakukan. Coba lagi sebentar lagi.',
          );
        }
        const data = (await response.json()) as LookupResult;
        setResult(data);
        void cacheLookupResultIfRed(data).catch(() => {});
      } catch (fetchCause) {
        if (fetchCause instanceof Error && (fetchCause.name === 'AbortError' || fetchCause instanceof TypeError)) {
          await fallbackToOffline(value);
          return;
        }
        throw fetchCause;
      } finally {
        window.clearTimeout(timeoutId);
      }
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : 'Terjadi kendala saat mencari. Coba lagi.');
    } finally {
      setLoading(false);
    }
  }

  return (
    <>
      <form className="search" onSubmit={handleSubmit}>
        <label className="sr-only" htmlFor="q">Nomor rekening, nomor telepon, atau tautan</label>
        <input
          id="q"
          name="q"
          value={query}
          onChange={(event) => setQuery(event.target.value)}
          placeholder="Masukkan nomor atau tautan"
          autoComplete="off"
          spellCheck={false}
          required
        />
        <button className="paste" type="button" onClick={pasteFromClipboard}>Tempel</button>
        <button className="submit" type="submit" aria-label="Periksa" disabled={loading}>
          {loading ? <span className="spinner" aria-hidden="true" /> : '→'}
        </button>
      </form>
      <p className="hint" aria-live="polite">{pasteMessage || 'Data yang belum ditemukan bukan jaminan aman.'}</p>
      <div className="offline-bar" aria-live="polite">
        <span>
          {isOnline ? 'Daring' : 'Luring'} · Cache risiko tinggi: {syncStatus.count} data
          {syncStatus.lastSyncedAt ? ` (diperbarui ${formatSyncTime(syncStatus.lastSyncedAt)})` : ''}
        </span>
        {isOnline && (
          <button type="button" className="sync-button" onClick={() => void runSync()} disabled={syncing}>
            {syncing ? 'Menyinkronkan…' : 'Sinkronkan'}
          </button>
        )}
      </div>

      {error && <p className="error-message" role="alert">{error}</p>}
      {result && <section className={`result-card risk-${result.riskLevel.toLowerCase()}`} aria-live="polite" aria-labelledby="result-title">
        <div className="result-icon" aria-hidden="true">{riskCopy[result.riskLevel].icon}</div>
        <div className="result-content">
          <p className="result-kicker">{entityLabels[result.entityType]} · {result.normalizedValue}</p>
          <h2 id="result-title">{result.found ? riskCopy[result.riskLevel].title : 'Belum ada data terverifikasi'}</h2>
          <p>{result.found ? riskCopy[result.riskLevel].detail : 'Belum ada laporan terverifikasi untuk data ini. Tetap waspada dan pastikan identitas penerima sebelum bertransaksi.'}</p>
          {result.offline && (
            <p className="offline-notice">
              Hasil dari penyimpanan offline (diperbarui {formatSyncTime(result.syncedAt)}). Data mungkin belum terbaru.
            </p>
          )}
          {result.verifiedReportCount > 0 && <div className="result-meta">
            <span>{result.verifiedReportCount} laporan terverifikasi</span>
            {result.totalLossReported > 0 && <span>Total kerugian dilaporkan: Rp{new Intl.NumberFormat('id-ID').format(result.totalLossReported)}</span>}
          </div>}
          {result.scamCategories.length > 0 && <p className="category-list">Modus dilaporkan: {result.scamCategories.join(', ')}</p>}
          {result.entityType === 'URL_DOMAIN' && result.threatCheck && (
            <p className="category-list" role="status">
              Pemeriksaan {result.threatCheck.provider || 'ancaman web'}:{' '}
              {result.threatCheck.status === 'KNOWN_THREAT' && `tercantum sebagai ${result.threatCheck.threatTypes.join(', ') || 'ancaman web'}. Hindari membuka tautan ini.`}
              {result.threatCheck.status === 'NO_KNOWN_THREAT' && 'tidak ditemukan pada daftar ancaman yang diperiksa. Ini bukan jaminan aman.'}
              {result.threatCheck.status === 'NOT_CONFIGURED' && 'belum dikonfigurasi.'}
              {result.threatCheck.status === 'UNAVAILABLE' && 'sedang tidak tersedia; hasil belum terverifikasi.'}
            </p>
          )}
          <div className="result-actions">
            <Link
              className="action-link"
              href={`/laporkan?query=${encodeURIComponent(result.normalizedValue)}${result.providerCode ? `&provider=${encodeURIComponent(result.providerCode)}` : ''}`}
            >
              Laporkan data ini
            </Link>
            <button
              type="button"
              className="share-button"
              onClick={async () => {
                const params = new URLSearchParams({ q: result.normalizedValue });
                if (result.providerCode) params.set('provider', result.providerCode);
                const shareUrl = `${window.location.origin}/cek?${params.toString()}`;
                try {
                  if (navigator.share) {
                    await navigator.share({
                      title: `CekAman: ${result.normalizedValue}`,
                      url: shareUrl,
                    });
                    setShareMessage('Tautan dibagikan.');
                  } else {
                    await navigator.clipboard.writeText(shareUrl);
                    setShareMessage('Tautan hasil disalin.');
                  }
                } catch {
                  setShareMessage('Salin tautan secara manual dari bilah alamat.');
                }
              }}
            >
              Bagikan hasil
            </button>
            <Link
              className="action-link"
              href={`/sanggah?q=${encodeURIComponent(result.normalizedValue)}${result.providerCode ? `&provider=${encodeURIComponent(result.providerCode)}` : ''}`}
            >
              Ajukan hak jawab
            </Link>
            <Link className="action-link" href="https://iasc.ojk.go.id" target="_blank" rel="noopener noreferrer">
              IASC OJK ↗
            </Link>
            <Link className="action-link" href="https://cekrekening.id" target="_blank" rel="noopener noreferrer">
              CekRekening ↗
            </Link>
            {shareMessage && <span className="share-feedback">{shareMessage}</span>}
          </div>
        </div>
      </section>}
    </>
  );
}
