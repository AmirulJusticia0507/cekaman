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
      <footer>
        <span>Informasi komunitas. Gunakan penilaian sendiri.</span>
        <nav aria-label="Rujukan resmi">
          <Link href="/laporkan">Siapkan bukti laporan</Link>
          <Link href="/sanggah">Hak jawab</Link>
          <Link href="/moderasi">Moderasi</Link>
          <Link href="https://iasc.ojk.go.id" target="_blank" rel="noopener noreferrer">Laporkan ke IASC <span aria-hidden="true">↗</span></Link>
          <Link href="https://cekrekening.id" target="_blank" rel="noopener noreferrer">CekRekening <span aria-hidden="true">↗</span></Link>
        </nav>
      </footer>
    </main>
  );
}
