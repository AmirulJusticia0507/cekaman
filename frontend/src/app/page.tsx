import Link from 'next/link';
import SearchPanel from './SearchPanel';

export default function Home() {
  return (
    <main className="shell">
      <section className="hero" aria-labelledby="title">
        <Link className="brand" href="/" aria-label="CekAman, halaman utama">
          <span className="brand-mark" aria-hidden="true">CA</span>
          <span>CekAman</span>
        </Link>
        <p className="eyebrow">CEK SEBELUM TRANSFER</p>
        <h1 id="title">Lebih tenang sebelum<br />kirim uang.</h1>
        <p className="intro">Periksa rekening, nomor WhatsApp, e-wallet, atau tautan yang terasa mencurigakan.</p>
        <SearchPanel />
      </section>
      <footer>
        <span>Informasi komunitas. Gunakan penilaian sendiri.</span>
        <nav aria-label="Rujukan resmi">
          <Link href="https://iasc.ojk.go.id" target="_blank" rel="noreferrer">Laporkan ke IASC <span aria-hidden="true">↗</span></Link>
          <Link href="https://cekrekening.id" target="_blank" rel="noreferrer">CekRekening <span aria-hidden="true">↗</span></Link>
        </nav>
      </footer>
    </main>
  );
}
