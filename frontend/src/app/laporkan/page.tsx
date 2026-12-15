import Link from 'next/link';
import AuthControl from '../AuthControl';
import ReportForm from './ReportForm';

type PageProps = { searchParams: Promise<{ query?: string | string[]; provider?: string | string[] }> };

export default async function ReportEvidencePage({ searchParams }: PageProps) {
  const params = await searchParams;
  const query = Array.isArray(params.query) ? params.query[0] : params.query;
  const provider = Array.isArray(params.provider) ? params.provider[0] : params.provider;
  return (
    <main className="shell">
      <section className="hero evidence-page" aria-labelledby="page-title">
        <div className="topbar">
          <Link className="brand" href="/" aria-label="Kembali ke CekAman">
            <span className="brand-mark" aria-hidden="true">CA</span><span>CekAman</span>
          </Link>
          <AuthControl />
        </div>
        <p className="eyebrow">LAPORKAN DENGAN AMAN</p>
        <h1 id="page-title">Siapkan bukti<br />tanpa membuka data pribadi.</h1>
        <p className="intro">Ceritakan kejadian dan lampirkan salinan bukti yang telah Anda sensor. Gambar asli tidak dikirim.</p>
        <ReportForm initialQuery={query} initialProvider={provider} />
        <p className="back-link"><Link href="/">Kembali ke pencarian</Link></p>
      </section>
    </main>
  );
}
