'use client';

import { useEffect, useState } from 'react';

type RiskLevel = 'GREEN' | 'YELLOW' | 'RED';
type ModerationStatus = 'PENDING' | 'APPROVED' | 'REJECTED';

type QueueItem = {
  reportId: string;
  entityId: string;
  entityType: 'BANK_ACCOUNT' | 'EWALLET' | 'PHONE_WA' | 'URL_DOMAIN';
  normalizedValue: string;
  providerCode?: string;
  currentRiskLevel: RiskLevel;
  incidentDate?: string;
  lossAmount: number;
  scamCategory: string;
  chronology: string;
  evidenceCount: number;
  moderationStatus: ModerationStatus;
  evidenceVerified: boolean;
  moderatorNote?: string;
  createdAt: string;
};

type DecisionResult = {
  reportId: string;
  entityId: string;
  moderationStatus: ModerationStatus;
  evidenceVerified: boolean;
  entityRiskLevel: RiskLevel;
  verifiedReportCount: number;
  totalLossReported: number;
};

const entityLabels: Record<QueueItem['entityType'], string> = {
  BANK_ACCOUNT: 'Rekening bank',
  EWALLET: 'E-wallet',
  PHONE_WA: 'Nomor telepon / WhatsApp',
  URL_DOMAIN: 'Domain / tautan',
};

export default function ModerationDashboard() {
  const [authState, setAuthState] = useState<'loading' | 'unauthenticated' | 'forbidden' | 'ready'>('loading');
  const [statusFilter, setStatusFilter] = useState<ModerationStatus>('PENDING');
  const [items, setItems] = useState<QueueItem[]>([]);
  const [loadingList, setLoadingList] = useState(false);
  const [error, setError] = useState('');
  const [feedback, setFeedback] = useState('');
  const [notes, setNotes] = useState<Record<string, string>>({});
  const [verifiedFlags, setVerifiedFlags] = useState<Record<string, boolean>>({});
  const [busyId, setBusyId] = useState<string | null>(null);

  async function loadQueue(targetStatus: ModerationStatus) {
    setLoadingList(true);
    setError('');
    try {
      const response = await fetch(`/api/v1/moderation/reports?status=${targetStatus}`, {
        headers: { Accept: 'application/json' },
        cache: 'no-store',
      });
      if (response.status === 401) {
        setAuthState('unauthenticated');
        return;
      }
      if (response.status === 403) {
        setAuthState('forbidden');
        return;
      }
      if (!response.ok) {
        throw new Error('Gagal memuat antrean moderasi.');
      }
      const data = (await response.json()) as { items?: QueueItem[] };
      setItems(data.items ?? []);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : 'Terjadi kendala saat memuat antrean.');
    } finally {
      setLoadingList(false);
    }
  }

  useEffect(() => {
    async function checkSession() {
      try {
        const res = await fetch('/api/v1/me', {
          headers: { Accept: 'application/json' },
          cache: 'no-store',
        });
        if (res.status === 401) {
          setAuthState('unauthenticated');
          return;
        }
        if (!res.ok) {
          setAuthState('unauthenticated');
          return;
        }
        const me = (await res.json()) as { authenticated?: boolean; role?: string };
        if (!me.authenticated) {
          setAuthState('unauthenticated');
          return;
        }
        if (me.role !== 'MODERATOR' && me.role !== 'ADMIN') {
          setAuthState('forbidden');
          return;
        }
        setAuthState('ready');
        await loadQueue('PENDING');
      } catch {
        setError('Tidak dapat memeriksa sesi masuk.');
        setAuthState('unauthenticated');
      }
    }
    void checkSession();
  }, []);

  async function submitDecision(reportId: string, decision: 'APPROVED' | 'REJECTED') {
    setBusyId(reportId);
    setError('');
    setFeedback('');
    const evidenceVerified = decision === 'APPROVED' && Boolean(verifiedFlags[reportId]);
    const moderatorNote = (notes[reportId] ?? '').trim();

    try {
      const response = await fetch(`/api/v1/moderation/reports/${encodeURIComponent(reportId)}/decision`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Accept: 'application/json',
        },
        body: JSON.stringify({
          status: decision,
          evidenceVerified,
          moderatorNote,
        }),
      });
      const data = (await response.json().catch(() => ({}))) as Partial<DecisionResult> & {
        message?: string;
      };
      if (!response.ok) {
        throw new Error(data.message || 'Keputusan moderasi gagal disimpan.');
      }
      setFeedback(
        `Laporan diperbarui (${data.moderationStatus}). Risiko entitas sekarang: ${data.entityRiskLevel} (${data.verifiedReportCount} laporan terverifikasi).`,
      );
      setItems((prev) => prev.filter((item) => item.reportId !== reportId));
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : 'Gagal memproses keputusan.');
    } finally {
      setBusyId(null);
    }
  }

  if (authState === 'loading') {
    return <p className="hint">Memeriksa sesi moderator…</p>;
  }

  if (authState === 'unauthenticated') {
    return (
      <section className="result-card risk-yellow">
        <div className="result-icon" aria-hidden="true">?</div>
        <div className="result-content">
          <p className="result-kicker">Autentikasi diperlukan</p>
          <h2>Masuk sebagai moderator</h2>
          <p>Silakan masuk dengan akun Google yang memiliki peran moderator untuk meninjau laporan.</p>
          <div className="result-actions">
            <a className="action-link" href="/auth/google/login">Masuk dengan Google</a>
          </div>
        </div>
      </section>
    );
  }

  if (authState === 'forbidden') {
    return (
      <section className="result-card risk-red">
        <div className="result-icon" aria-hidden="true">!</div>
        <div className="result-content">
          <p className="result-kicker">Akses terbatas</p>
          <h2>Halaman khusus moderator</h2>
          <p>Akun Anda belum memiliki hak akses moderator atau admin untuk meninjau laporan.</p>
        </div>
      </section>
    );
  }

  return (
    <div className="mod-container">
      <div className="mod-tabs" role="tablist" aria-label="Filter status laporan">
        {(['PENDING', 'APPROVED', 'REJECTED'] as ModerationStatus[]).map((status) => (
          <button
            key={status}
            type="button"
            role="tab"
            aria-selected={statusFilter === status}
            className={`mod-tab ${statusFilter === status ? 'is-active' : ''}`}
            onClick={() => {
              setStatusFilter(status);
              void loadQueue(status);
            }}
          >
            {status}
          </button>
        ))}
      </div>

      {feedback && (
        <p className="mod-feedback" role="status">
          {feedback}
        </p>
      )}
      {error && (
        <p className="error-message" role="alert">
          {error}
        </p>
      )}

      {loadingList ? (
        <p className="hint">Memuat antrean laporan…</p>
      ) : items.length === 0 ? (
        <p className="hint">Tidak ada laporan berstatus {statusFilter}.</p>
      ) : (
        <div className="mod-list">
          {items.map((item) => (
            <article key={item.reportId} className={`result-card risk-${item.currentRiskLevel.toLowerCase()}`}>
              <div className="result-content" style={{ width: '100%' }}>
                <p className="result-kicker">
                  {entityLabels[item.entityType]}
                  {item.providerCode ? ` (${item.providerCode})` : ''} · {item.normalizedValue} · Risiko saat ini:{' '}
                  <strong>{item.currentRiskLevel}</strong>
                </p>
                <h2>{item.scamCategory}</h2>
                <p>{item.chronology}</p>
                <div className="result-meta">
                  <span>{item.evidenceCount} bukti privat terlampir</span>
                  {item.lossAmount > 0 && (
                    <span>Kerugian: Rp{new Intl.NumberFormat('id-ID').format(item.lossAmount)}</span>
                  )}
                  {item.incidentDate && <span>Tanggal kejadian: {item.incidentDate}</span>}
                </div>

                {item.moderationStatus === 'PENDING' && (
                  <div className="mod-controls">
                    <label className="mod-check">
                      <input
                        type="checkbox"
                        checked={Boolean(verifiedFlags[item.reportId])}
                        onChange={(event) =>
                          setVerifiedFlags((prev) => ({ ...prev, [item.reportId]: event.target.checked }))
                        }
                      />
                      <span>Bukti dikonfirmasi valid (otomatis menandai entitas RED saat disetujui)</span>
                    </label>
                    <input
                      type="text"
                      className="mod-note-input"
                      value={notes[item.reportId] ?? ''}
                      onChange={(event) =>
                        setNotes((prev) => ({ ...prev, [item.reportId]: event.target.value }))
                      }
                      placeholder="Catatan moderator (opsional)"
                    />
                    <div className="result-actions">
                      <button
                        type="button"
                        className="submit-dispute"
                        disabled={busyId === item.reportId}
                        onClick={() => void submitDecision(item.reportId, 'APPROVED')}
                      >
                        {busyId === item.reportId ? 'Memproses…' : 'Setujui (Approve)'}
                      </button>
                      <button
                        type="button"
                        className="reject-button"
                        disabled={busyId === item.reportId}
                        onClick={() => void submitDecision(item.reportId, 'REJECTED')}
                      >
                        Tolak (Reject)
                      </button>
                    </div>
                  </div>
                )}
              </div>
            </article>
          ))}
        </div>
      )}
    </div>
  );
}
