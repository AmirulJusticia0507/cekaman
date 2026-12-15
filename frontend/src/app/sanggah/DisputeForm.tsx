'use client';

import { FormEvent, useState } from 'react';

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
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState('');
  const [ticket, setTicket] = useState<DisputeTicketResponse | null>(null);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError('');
    setTicket(null);

    const rebuttalProofUrls = proofUrlsText
      .split(/\r?\n|,/)
      .map((item) => item.trim())
      .filter(Boolean);

    if (rebuttalProofUrls.length === 0) {
      setError('Masukkan minimal 1 tautan bukti klarifikasi (https://...).');
      return;
    }

    setSubmitting(true);
    try {
      const response = await fetch('/api/v1/disputes', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Accept: 'application/json',
        },
        body: JSON.stringify({
          query: query.trim(),
          provider: provider.trim(),
          claimantName: claimantName.trim(),
          claimantContact: claimantContact.trim(),
          rebuttalChronology: rebuttalChronology.trim(),
          rebuttalProofUrls,
        }),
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
        <label htmlFor="proof-urls">Tautan bukti klarifikasi (1 tautan per baris)</label>
        <textarea
          id="proof-urls"
          rows={3}
          value={proofUrlsText}
          onChange={(event) => setProofUrlsText(event.target.value)}
          placeholder="https://contoh.id/bukti-klarifikasi.pdf"
          required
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
