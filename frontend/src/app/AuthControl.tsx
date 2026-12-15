'use client';

import Link from 'next/link';
import { useEffect, useState } from 'react';

type SessionResponse = { authenticated: true; role: string };

export default function AuthControl() {
  const [session, setSession] = useState<SessionResponse | null>(null);
  const [checking, setChecking] = useState(true);
  const [signingOut, setSigningOut] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    let active = true;
    fetch('/api/v1/me', { cache: 'no-store' })
      .then(async (response) => response.ok ? await response.json() as SessionResponse : null)
      .then((value) => { if (active) setSession(value); })
      .catch(() => { if (active) setSession(null); })
      .finally(() => { if (active) setChecking(false); });
    return () => { active = false; };
  }, []);

  async function signOut() {
    setSigningOut(true);
    setError('');
    try {
      const response = await fetch('/auth/google/logout', { method: 'POST' });
      if (response.ok) setSession(null);
      else setError('Tidak dapat keluar sekarang. Coba lagi.');
    } catch {
      setError('Tidak dapat keluar sekarang. Periksa koneksi lalu coba lagi.');
    } finally {
      setSigningOut(false);
    }
  }

  if (checking) return <span className="auth-placeholder" aria-hidden="true" />;
  if (!session) return <Link className="auth-link" href="/auth/google/login">Masuk dengan Google</Link>;
  return (
    <div className="auth-state">
      <span className="auth-role">{session.role === 'USER' ? 'Akun terhubung' : session.role}</span>
      <button className="sign-out" type="button" onClick={signOut} disabled={signingOut}>
        {signingOut ? 'Keluar…' : 'Keluar'}
      </button>
      {error && <span className="auth-error" role="alert">{error}</span>}
    </div>
  );
}
