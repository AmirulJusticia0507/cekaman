'use client';

import { FormEvent, useState } from 'react';

type RiskLevel = 'GREEN' | 'YELLOW' | 'RED';
type LookupResult = {
  found: boolean;
  entityType: 'BANK_ACCOUNT' | 'EWALLET' | 'PHONE_WA' | 'URL_DOMAIN';
  normalizedValue: string;
  riskLevel: RiskLevel;
  verifiedReportCount: number;
  totalLossReported: number;
  scamCategories: string[];
  lastReportedAt: string | null;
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

export default function SearchPanel() {
  const [query, setQuery] = useState('');
  const [result, setResult] = useState<LookupResult | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [pasteMessage, setPasteMessage] = useState('');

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

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const value = query.trim();
    if (!value) return;

    setLoading(true);
    setError('');
    setPasteMessage('');
    setResult(null);
    try {
      const response = await fetch(`/api/v1/lookup?q=${encodeURIComponent(value)}`, {
        headers: { Accept: 'application/json' },
        cache: 'no-store',
      });
      if (!response.ok) {
        throw new Error(response.status === 429 ? 'Terlalu banyak pencarian. Tunggu sebentar lalu coba lagi.' : 'Pencarian belum dapat dilakukan. Coba lagi sebentar lagi.');
      }
      setResult(await response.json() as LookupResult);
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

      {error && <p className="error-message" role="alert">{error}</p>}
      {result && <section className={`result-card risk-${result.riskLevel.toLowerCase()}`} aria-live="polite" aria-labelledby="result-title">
        <div className="result-icon" aria-hidden="true">{riskCopy[result.riskLevel].icon}</div>
        <div className="result-content">
          <p className="result-kicker">{entityLabels[result.entityType]} · {result.normalizedValue}</p>
          <h2 id="result-title">{result.found ? riskCopy[result.riskLevel].title : 'Belum ada data terverifikasi'}</h2>
          <p>{result.found ? riskCopy[result.riskLevel].detail : 'Belum ada laporan terverifikasi untuk data ini. Tetap waspada dan pastikan identitas penerima sebelum bertransaksi.'}</p>
          {result.verifiedReportCount > 0 && <div className="result-meta">
            <span>{result.verifiedReportCount} laporan terverifikasi</span>
            {result.totalLossReported > 0 && <span>Total kerugian dilaporkan: Rp{new Intl.NumberFormat('id-ID').format(result.totalLossReported)}</span>}
          </div>}
          {result.scamCategories.length > 0 && <p className="category-list">Modus dilaporkan: {result.scamCategories.join(', ')}</p>}
        </div>
      </section>}
    </>
  );
}
