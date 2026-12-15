'use client';

import { FormEvent, useEffect, useRef, useState } from 'react';
import EvidenceCanvas from '../../components/EvidenceCanvas';

type AuthState = 'checking' | 'signed-in' | 'signed-out';
type CreatedReport = { reportId: string; moderationStatus: string; createdAt: string };

const providers = [
  ['DANA', 'DANA'], ['OVO', 'OVO'], ['GOPAY', 'GoPay'], ['SHOPEEPAY', 'ShopeePay'], ['LINKAJA', 'LinkAja'],
  ['BCA', 'BCA'], ['BRI', 'BRI'], ['MANDIRI', 'Mandiri'], ['BNI', 'BNI'], ['BSI', 'BSI'], ['CIMB', 'CIMB'],
] as const;

export default function ReportForm({ initialQuery = '', initialProvider = '' }: { initialQuery?: string; initialProvider?: string }) {
  const formRef = useRef<HTMLFormElement>(null);
  const [authState, setAuthState] = useState<AuthState>('checking');
  const [evidence, setEvidence] = useState<File | null>(null);
  const [evidenceKey, setEvidenceKey] = useState(0);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState('');
  const [created, setCreated] = useState<CreatedReport | null>(null);

  useEffect(() => {
    let active = true;
    fetch('/api/v1/me', { cache: 'no-store' })
      .then((response) => { if (active) setAuthState(response.ok ? 'signed-in' : 'signed-out'); })
      .catch(() => { if (active) setAuthState('signed-out'); });
    return () => { active = false; };
  }, []);

  function setRedactedEvidence(file: File | null) {
    setError('');
    if (file && file.size > 10 * 1024 * 1024) {
      setEvidence(null);
      setError('PNG hasil sensor melebihi batas unggah 10 MB. Pilih gambar dengan resolusi lebih kecil atau buat ulang sensor.');
      return;
    }
    setEvidence(file);
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (authState !== 'signed-in') {
      setError('Masuk dengan Google sebelum mengirim. Setelah kembali, pilih ulang gambar karena lampiran tidak disimpan sebelum laporan dikirim.');
      return;
    }
    if (!evidence) {
      setError('Pilih gambar, tandai data pribadi, lalu buat salinan tersensor sebelum mengirim.');
      return;
    }

    setSubmitting(true);
    setError('');
    setCreated(null);
    const form = new FormData(event.currentTarget);
    form.append('evidence', evidence, evidence.name);
    try {
      const response = await fetch('/api/v1/reports', { method: 'POST', body: form });
      const payload = await response.json().catch(() => null);
      if (!response.ok) {
        const message = typeof payload?.message === 'string' ? payload.message : 'Laporan belum dapat dikirim. Coba lagi nanti.';
        if (response.status === 401) setAuthState('signed-out');
        throw new Error(message);
      }
      setCreated(payload as CreatedReport);
      setEvidence(null);
      setEvidenceKey((current) => current + 1);
      formRef.current?.reset();
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : 'Laporan belum dapat dikirim. Periksa koneksi lalu coba lagi.');
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <>
      <section className="report-auth-note" aria-live="polite">
        {authState === 'checking' && <p>Memeriksa status akun…</p>}
        {authState === 'signed-out' && <p>Masuk dengan Google diperlukan untuk mengirim laporan. <a href="/auth/google/login">Masuk sekarang</a></p>}
        {authState === 'signed-in' && <p>Akun terhubung. Laporan baru akan masuk antrean moderasi.</p>}
      </section>
      <form ref={formRef} className="report-form" onSubmit={handleSubmit}>
        <div className="field">
          <label htmlFor="report-query">Nomor rekening, nomor telepon, atau domain</label>
          <input id="report-query" name="query" required maxLength={512} defaultValue={initialQuery} placeholder="Contoh: 0812… atau contoh.id" />
        </div>
        <div className="field">
          <label htmlFor="report-provider">Bank atau penyedia e-wallet (opsional)</label>
          <select id="report-provider" name="provider" defaultValue={initialProvider}>
            <option value="">Tidak tahu / bukan nomor rekening</option>
            {providers.map(([code, label]) => <option key={code} value={code}>{label}</option>)}
          </select>
        </div>
        <div className="field-row">
          <div className="field">
            <label htmlFor="report-category">Modus yang dilaporkan</label>
            <select id="report-category" name="scamCategory" required defaultValue="">
              <option value="" disabled>Pilih modus</option>
              <option value="JASTIP">Jasa titip palsu</option>
              <option value="BARANG_SECOND">Barang bekas / jual beli</option>
              <option value="PHISHING_APK">Phishing atau APK berbahaya</option>
              <option value="INVESTASI_BODONG">Investasi bodong</option>
              <option value="LOWONGAN_PALSU">Lowongan palsu</option>
              <option value="LAINNYA">Lainnya</option>
            </select>
          </div>
          <div className="field field-small">
            <label htmlFor="report-date">Tanggal kejadian (opsional)</label>
            <input id="report-date" name="incidentDate" type="date" max={new Date().toISOString().slice(0, 10)} />
          </div>
          <div className="field field-small">
            <label htmlFor="report-loss">Kerugian (Rp, opsional)</label>
            <input id="report-loss" name="lossAmount" type="number" min="0" step="1" inputMode="numeric" placeholder="0" />
          </div>
        </div>
        <div className="field">
          <label htmlFor="report-chronology">Kronologi singkat</label>
          <textarea id="report-chronology" name="chronology" required maxLength={5000} rows={5} placeholder="Ceritakan urutan kejadian dan cara transaksi berlangsung. Jangan tulis data pribadi yang tidak diperlukan." />
        </div>

        <EvidenceCanvas key={evidenceKey} onRedacted={setRedactedEvidence} />
        <label className="report-attestation">
          <input name="confirmAccuracy" type="checkbox" required />
          <span>Saya menyatakan laporan ini berdasarkan kejadian dan bukti yang saya sampaikan dengan sebenar-benarnya.</span>
        </label>
        {error && <p className="error-message" role="alert">{error}</p>}
        {created && <section className="report-success" role="status">
          <h2>Laporan berhasil dikirim</h2>
          <p>Nomor tiket: <strong>{created.reportId}</strong>. Status: <strong>{created.moderationStatus}</strong>. Laporan akan ditinjau moderator sebelum memengaruhi status risiko.</p>
        </section>}
        <button className="submit-dispute" type="submit" disabled={submitting || authState === 'checking'}>
          {submitting ? 'Mengirim laporan…' : 'Kirim laporan untuk ditinjau'}
        </button>
      </form>
    </>
  );
}
