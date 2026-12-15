import Link from 'next/link';
import ModerationDashboard from './ModerationDashboard';

export const dynamic = 'force-dynamic';

export default function ModerasiPage() {
  return (
    <div className="shell">
      <main className="hero">
        <Link className="brand" href="/">
          <span className="brand-mark" aria-hidden="true">CA</span>
          <span>CekAman</span>
        </Link>
        <p className="eyebrow">PANEL MODERATOR</p>
        <h1>Moderasi laporan.</h1>
        <p className="intro">
          Tinjau laporan yang masuk, konfirmasi keabsahan bukti, dan perbarui tingkat risiko entitas
          secara atomik.
        </p>

        <ModerationDashboard />

        <div className="result-actions">
          <Link className="action-link" href="/">
            Kembali ke pencarian
          </Link>
        </div>
      </main>
    </div>
  );
}
