import Link from 'next/link';

export default function Home() {
  return (
    <main className="shell">
      <section className="hero" aria-labelledby="title">
        <div className="brand-mark" aria-hidden="true">CA</div>
        <p className="eyebrow">CEK SEBELUM TRANSFER</p>
        <h1 id="title">Lebih tenang sebelum<br />kirim uang.</h1>
        <p className="intro">Periksa rekening, nomor WhatsApp, e-wallet, atau tautan yang terasa mencurigakan.</p>
        <form className="search" action="/" method="get">
          <label className="sr-only" htmlFor="q">Nomor rekening, nomor telepon, atau tautan</label>
          <input id="q" name="q" placeholder="Masukkan nomor atau tautan" autoComplete="off" />
          <button className="paste" type="button" aria-label="Tempel dari papan klip">Tempel</button>
          <button className="submit" type="submit" aria-label="Periksa">→</button>
        </form>
        <p className="hint">Data belum ditemukan berarti belum ada informasi terverifikasi, bukan jaminan aman.</p>
      </section>
      <footer><span>Informasi komunitas, gunakan penilaian sendiri.</span><Link href="https://iasc.ojk.go.id">Laporkan ke IASC ↗</Link></footer>
    </main>
  );
}
