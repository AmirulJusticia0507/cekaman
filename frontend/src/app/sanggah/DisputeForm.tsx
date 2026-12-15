'use client';

import { FormEvent, useState } from 'react';
import RecaptchaCheckbox from '../../components/RecaptchaCheckbox';

type DisputeTicketResponse = {
  ticketId: string;
  entityType: string;
  normalizedValue: string;
  providerCode?: string;
  status: string;
  createdAt: string;
};

export default function DisputeForm({
  initialQuery = '',
  initialProvider = '',
}: {
  initialQuery?: string;
  initialProvider?: string;
}) {
  const [query, setQuery] = useState(initialQuery);
  const [provider, setProvider] = useState(initialProvider);
  const [claimantName, setClaimantName] = useState('');
  const [claimantContact, setClaimantContact] = useState('');
  const [rebuttalChronology, setRebuttalChronology] = useState('');
  const [proofUrlsText, setProofUrlsText] = useState('');
  const [evidenceFiles, setEvidenceFiles] = useState<File[]>([]);
  const [evidenceInputKey, setEvidenceInputKey] = useState(0);
  const [website, setWebsite] = useState('');
  const [recaptchaToken, setRecaptchaToken] = useState('');
  const [recaptchaResetSignal, setRecaptchaResetSignal] = useState(0);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState('');
  const [ticket, setTicket] = useState<DisputeTicketResponse | null>(null);
  const recaptchaSiteKey = process.env.NEXT_PUBLIC_RECAPTCHA_SITE_KEY?.trim() ?? '';

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError('');
    setTicket(null);

    const rebuttalProofUrls = proofUrlsText
      .split(/\r?\n|,/)
      .map((item) => item.trim())
      .filter(Boolean);

    if (rebuttalProofUrls.length === 0 && evidenceFiles.length === 0) {
      setError('Tambahkan tautan bukti atau unggah minimal satu gambar bukti.');
      return;
    }
    if (rebuttalProofUrls.length + evidenceFiles.length > 5) {
      setError('Maksimal 5 bukti gabungan berupa tautan dan gambar.');
      return;
    }
    if (!recaptchaSiteKey) {
      setError('Formulir belum dapat dikirim karena verifikasi keamanan belum dikonfigurasi.');
      return;
    }
    if (!recaptchaToken) {
      setError('Centang verifikasi keamanan Google sebelum mengirim sanggahan.');
      return;
    }

    setSubmitting(true);
    try {
      const requestBody: Record<string, string | string[]> = {
        query: query.trim(),
        provider: provider.trim(),
        claimantName: claimantName.trim(),
        claimantContact: claimantContact.trim(),
        rebuttalChronology: rebuttalChronology.trim(),
        rebuttalProofUrls,
        recaptchaToken,
        website,
      };
      let body: BodyInit;
      const headers: Record<string, string> = { Accept: 'application/json' };
      if (evidenceFiles.length > 0) {
        const formData = new FormData();
        for (const [name, value] of Object.entries(requestBody)) {
          formData.append(name, Array.isArray(value) ? value.join('\n') : value);
        }
        for (const file of evidenceFiles) formData.append('proofEvidence', file, file.name);
        body = formData;
      } else {
        headers['Content-Type'] = 'application/json';
        body = JSON.stringify(requestBody);
      }
      const response = await fetch('/api/v1/disputes', {
        method: 'POST',
        headers,
        body,
      });

      const data = (await response.json().catch(() => ({}))) as Partial<DisputeTicketResponse> & {
        message?: string;
      };

      if (!response.ok) {
        throw new Error(
          data.message || 'Pengajuan hak jawab belum dapat diproses. Periksa kembali isian Anda.',
        );
      }

      setTicket(data as DisputeTicketResponse);
      setRebuttalChronology('');
      setProofUrlsText('');
      setEvidenceFiles([]);
      setEvidenceInputKey((current) => current + 1);
      setRecaptchaToken('');
      setRecaptchaResetSignal((current) => current + 1);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : 'Terjadi kendala saat mengirim hak jawab.');
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <form className="dispute-form" onSubmit={handleSubmit}>
      <div className="field-row">
        <div className="field">
          <label htmlFor="dispute-query">Nomor rekening, telepon, e-wallet, atau tautan</label>
          <input
            id="dispute-query"
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Contoh: 081234567890 atau 1234567890"
            required
          />
        </div>
        <div className="field field-small">
          <label htmlFor="dispute-provider">Bank / penyedia (opsional)</label>
          <input
            id="dispute-provider"
            value={provider}
            onChange={(event) => setProvider(event.target.value)}
            placeholder="BCA, BRI, DANA"
          />
        </div>
      </div>

      <div className="field-row">
        <div className="field">
          <label htmlFor="claimant-name">Nama pemohon</label>
          <input
            id="claimant-name"
            value={claimantName}
            onChange={(event) => setClaimantName(event.target.value)}
            placeholder="Nama lengkap atau nama usaha"
            required
          />
        </div>
        <div className="field">
          <label htmlFor="claimant-contact">Kontak pemohon (privat, tidak dipublikasikan)</label>
          <input
            id="claimant-contact"
            value={claimantContact}
            onChange={(event) => setClaimantContact(event.target.value)}
            placeholder="Email atau nomor WhatsApp aktif"
            required
          />
        </div>
      </div>

      <div className="field">
        <label htmlFor="rebuttal-chronology">Kronologi hak jawab / klarifikasi</label>
        <textarea
          id="rebuttal-chronology"
          rows={4}
          value={rebuttalChronology}
          onChange={(event) => setRebuttalChronology(event.target.value)}
          placeholder="Jelaskan konteks transaksi, klarifikasi kepemilikan, atau penyelesaian yang sudah dilakukan."
          required
        />
      </div>

      <div className="field">
        <label htmlFor="proof-urls">Tautan bukti klarifikasi (opsional jika mengunggah)</label>
        <textarea
          id="proof-urls"
          rows={3}
          value={proofUrlsText}
          onChange={(event) => setProofUrlsText(event.target.value)}
          placeholder="https://contoh.id/bukti-klarifikasi (1 tautan per baris)"
        />
      </div>

      <div className="field">
        <label htmlFor="proof-evidence">Atau unggah gambar bukti (opsional)</label>
        <input
          key={evidenceInputKey}
          id="proof-evidence"
          type="file"
          accept="image/jpeg,image/png"
          multiple
          onChange={(event) => {
            const selected = Array.from(event.currentTarget.files ?? []);
            if (selected.length > 3) {
              setEvidenceFiles([]);
              setError('Pilih maksimal 3 gambar bukti.');
              event.currentTarget.value = '';
              return;
            }
            if (selected.some((file) => file.size > 10 * 1024 * 1024)) {
              setEvidenceFiles([]);
              setError('Setiap gambar bukti maksimal 10 MB.');
              event.currentTarget.value = '';
              return;
            }
            if (selected.reduce((total, file) => total + file.size, 0) > 24 * 1024 * 1024) {
              setEvidenceFiles([]);
              setError('Ukuran gabungan gambar bukti maksimal 24 MB.');
              event.currentTarget.value = '';
              return;
            }
            setError('');
            setEvidenceFiles(selected);
          }}
        />
        <p className="evidence-note">Format JPG atau PNG, maksimal 3 gambar (10 MB per gambar). Metadata gambar akan dibersihkan dan file disimpan privat.</p>
        {evidenceFiles.length > 0 && <p className="evidence-note">Dipilih: {evidenceFiles.map((file) => file.name).join(', ')}</p>}
      </div>

      <div className="field">
        <span className="field-label">Verifikasi keamanan</span>
        <RecaptchaCheckbox
          siteKey={recaptchaSiteKey}
          onToken={setRecaptchaToken}
          resetSignal={recaptchaResetSignal}
        />
      </div>

      <div className="sr-only" aria-hidden="true">
        <label htmlFor="dispute-website">Situs web</label>
        <input
          id="dispute-website"
          name="website"
          tabIndex={-1}
          autoComplete="off"
          value={website}
          onChange={(event) => setWebsite(event.target.value)}
        />
      </div>

      {error && (
        <p className="error-message" role="alert">
          {error}
        </p>
      )}

      {ticket && (
        <section className="result-card risk-green" aria-live="polite">
          <div className="result-icon" aria-hidden="true">✓</div>
          <div className="result-content">
            <p className="result-kicker">
              Tiket hak jawab · {ticket.normalizedValue}
            </p>
            <h2>Hak jawab tercatat ({ticket.status})</h2>
            <p>
              Nomor tiket: <strong>{ticket.ticketId}</strong>. Tim moderator akan meninjau bukti
              klarifikasi Anda tanpa menghapus riwayat laporan yang ada.
            </p>
          </div>
        </section>
      )}

      <div className="result-actions">
        <button type="submit" className="submit-dispute" disabled={submitting}>
          {submitting ? 'Mengirim hak jawab…' : 'Kirim hak jawab'}
        </button>
      </div>
    </form>
  );
}
