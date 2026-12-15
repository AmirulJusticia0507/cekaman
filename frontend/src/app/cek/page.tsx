import type { Metadata } from 'next';
import Link from 'next/link';
import { fetchPublicLookup, type RiskLevel } from '../../lib/lookup/server';

export const dynamic = 'force-dynamic';

type CekPageProps = {
  searchParams: Promise<{ q?: string; provider?: string }>;
};

const riskCopy: Record<RiskLevel, { title: string; detail: string; icon: string }> = {
  RED: {
    title: 'Waspada, terindikasi penipuan',
    detail:
      'Laporan telah memenuhi proses verifikasi CekAman. Jangan lanjutkan transaksi sebelum memeriksa bukti dan menghubungi kanal resmi.',
    icon: '!',
  },
  YELLOW: {
    title: 'Belum ada data terverifikasi',
    detail:
      'Informasi belum cukup untuk menilai entitas ini. Tetap waspada dan gunakan metode pembayaran yang memberi perlindungan.',
    icon: '?',
  },
  GREEN: {
    title: 'Terverifikasi di CekAman',
    detail: 'Status terverifikasi di CekAman. Ini bukan jaminan bahwa transaksi selalu aman.',
    icon: '✓',
  },
};

const entityLabels = {
  BANK_ACCOUNT: 'Rekening bank',
  EWALLET: 'E-wallet',
  PHONE_WA: 'Nomor telepon / WhatsApp',
  URL_DOMAIN: 'Domain / tautan',
} as const;

export async function generateMetadata({ searchParams }: CekPageProps): Promise<Metadata> {
  const { q = '', provider } = await searchParams;
  const summary = q.trim() ? await fetchPublicLookup(q, provider) : null;
  const ogParams = new URLSearchParams();
  if (q.trim()) ogParams.set('q', summary?.normalizedValue ?? q.trim());
  if (summary?.providerCode ?? provider) {
    ogParams.set('provider', (summary?.providerCode ?? provider) as string);
  }
  const ogImageUrl = `/cek/og${ogParams.toString() ? `?${ogParams.toString()}` : ''}`;

  const title = summary
    ? `${summary.normalizedValue} (${summary.riskLevel}) — CekAman`
    : 'Hasil Pemeriksaan — CekAman';
  const description = summary
    ? `${riskCopy[summary.riskLevel].title}. ${summary.verifiedReportCount} laporan terverifikasi di CekAman.`
    : 'Periksa rekening, nomor telepon, e-wallet, dan tautan di CekAman sebelum bertransaksi.';

  return {
    title,
    description,
    openGraph: {
      title,
      description,
      type: 'website',
      images: [{ url: ogImageUrl, width: 1200, height: 630, alt: title }],
    },
    twitter: {
      card: 'summary_large_image',
      title,
      description,
      images: [ogImageUrl],
    },
  };
}

export default async function CekPage({ searchParams }: CekPageProps) {
  const { q = '', provider } = await searchParams;
  const summary = q.trim() ? await fetchPublicLookup(q, provider) : null;

  return (
    <div className="shell">
      <main className="hero">
        <Link className="brand" href="/">
          <span className="brand-mark" aria-hidden="true">CA</span>
          <span>CekAman</span>
        </Link>
        <p className="eyebrow">RINGKASAN PUBLIK</p>
        <h1>Hasil pemeriksaan</h1>

        {!summary ? (
          <section className="result-card risk-yellow">
            <div className="result-icon" aria-hidden="true">?</div>
            <div className="result-content">
              <p className="result-kicker">Tautan pemeriksaan</p>
              <h2>Data tidak valid atau kosong</h2>
              <p>Masukkan nomor rekening, nomor HP Indonesia, e-wallet, atau domain yang valid di halaman utama.</p>
            </div>
          </section>
        ) : (
          <section className={`result-card risk-${summary.riskLevel.toLowerCase()}`} aria-labelledby="shared-result-title">
            <div className="result-icon" aria-hidden="true">{riskCopy[summary.riskLevel].icon}</div>
            <div className="result-content">
              <p className="result-kicker">
                {entityLabels[summary.entityType]}
                {summary.providerCode ? ` (${summary.providerCode})` : ''} · {summary.normalizedValue}
              </p>
              <h2 id="shared-result-title">
                {summary.found ? riskCopy[summary.riskLevel].title : 'Belum ada data terverifikasi'}
              </h2>
              <p>
                {summary.found
                  ? riskCopy[summary.riskLevel].detail
                  : 'Belum ada laporan terverifikasi untuk data ini. Tetap waspada dan pastikan identitas penerima sebelum bertransaksi.'}
              </p>
              {summary.verifiedReportCount > 0 && (
                <div className="result-meta">
                  <span>{summary.verifiedReportCount} laporan terverifikasi</span>
                  {summary.totalLossReported > 0 && (
                    <span>
                      Total kerugian dilaporkan: Rp
                      {new Intl.NumberFormat('id-ID').format(summary.totalLossReported)}
                    </span>
                  )}
                </div>
              )}
              {summary.scamCategories.length > 0 && (
                <p className="category-list">Modus dilaporkan: {summary.scamCategories.join(', ')}</p>
              )}
            </div>
          </section>
        )}

        <div className="result-actions">
          <Link className="action-link" href="/">Periksa entitas lain</Link>
          {summary && (
            <Link
              className="action-link"
              href={`/sanggah?q=${encodeURIComponent(summary.normalizedValue)}${summary.providerCode ? `&provider=${encodeURIComponent(summary.providerCode)}` : ''}`}
            >
              Ajukan hak jawab
            </Link>
          )}
          <Link className="action-link" href="https://iasc.ojk.go.id" target="_blank" rel="noopener noreferrer">
            IASC OJK (iasc.ojk.go.id) ↗
          </Link>
          <Link className="action-link" href="https://cekrekening.id" target="_blank" rel="noopener noreferrer">
            CekRekening (cekrekening.id) ↗
          </Link>
        </div>
      </main>
    </div>
  );
}
