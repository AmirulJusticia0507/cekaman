import Link from 'next/link';
import DisputeForm from './DisputeForm';

export const dynamic = 'force-dynamic';

type SanggahPageProps = {
  searchParams: Promise<{ q?: string; provider?: string }>;
};

export default async function SanggahPage({ searchParams }: SanggahPageProps) {
  const { q = '', provider = '' } = await searchParams;

  return (
    <div className="shell">
      <main className="hero">
        <Link className="brand" href="/">
          <span className="brand-mark" aria-hidden="true">CA</span>
          <span>CekAman</span>
        </Link>
        <p className="eyebrow">HAK JAWAB &amp; SANGGAHAN</p>
        <h1>Ajukan hak jawab.</h1>
        <p className="intro">
          Pemilik rekening, nomor telepon, atau domain berhak menyampaikan klarifikasi beserta bukti
          pendukung untuk ditinjau moderator.
        </p>

        <DisputeForm initialQuery={q} initialProvider={provider} />

        <section className="official-card" aria-labelledby="official-title">
          <h2 id="official-title">Rujukan kanal resmi pemerintah</h2>
          <p>
            Untuk pelaporan resmi tindak penipuan atau pemblokiran rekening di Indonesia, gunakan
            kanal otoritas berikut:
          </p>
          <div className="result-actions">
            <Link
              className="action-link"
              href="https://iasc.ojk.go.id"
              target="_blank"
              rel="noopener noreferrer"
            >
              IASC OJK (iasc.ojk.go.id) ↗
            </Link>
            <Link
              className="action-link"
              href="https://cekrekening.id"
              target="_blank"
              rel="noopener noreferrer"
            >
              CekRekening Komdigi (cekrekening.id) ↗
            </Link>
            <Link className="action-link" href="/">
              Kembali ke pencarian
            </Link>
          </div>
        </section>
      </main>
    </div>
  );
}
