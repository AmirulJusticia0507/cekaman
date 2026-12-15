import Link from 'next/link';
import AuthControl from './AuthControl';
import SearchPanel from './SearchPanel';

export default function Home() {
  return (
    <main className="shell">
      <section className="hero" aria-labelledby="title">
        <div className="topbar">
          <Link className="brand" href="/" aria-label="CekAman, halaman utama">
            <span className="brand-mark" aria-hidden="true">CA</span>
            <span>CekAman</span>
          </Link>
          <AuthControl />
        </div>
        <p className="eyebrow">CEK SEBELUM TRANSFER</p>
        <h1 id="title">Lebih tenang sebelum<br />kirim uang.</h1>
        <p className="intro">Periksa rekening, nomor WhatsApp, e-wallet, atau tautan yang terasa mencurigakan.</p>
        <SearchPanel />
      </section>
      <footer className="site-footer">
        <div className="footer-note">
          <strong>CekAman</strong>
          <p>Hasil berdasarkan laporan komunitas dan pemeriksaan tautan. Tidak ada laporan bukan berarti pasti aman.</p>
        </div>
        <nav className="footer-links" aria-label="Layanan CekAman">
          <Link href="/laporkan">Kirim laporan</Link>
          <Link href="/sanggah">Ajukan sanggahan</Link>
          <Link href="/moderasi">Moderasi</Link>
        </nav>
        <nav className="footer-links footer-references" aria-label="Layanan resmi">
          <Link href="https://iasc.ojk.go.id" target="_blank" rel="noopener noreferrer">IASC OJK <span aria-hidden="true">↗</span></Link>
          <Link href="https://cekrekening.id" target="_blank" rel="noopener noreferrer">CekRekening <span aria-hidden="true">↗</span></Link>
        </nav>
      </footer>
    </main>
  );
}
