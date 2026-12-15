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
  if (!session) return (
    <Link className="auth-link" href="/auth/google/login">
      <svg className="google-mark" viewBox="0 0 48 48" aria-hidden="true" focusable="false">
        <path fill="#4285F4" d="M43.6 24.5c0-1.4-.1-2.8-.4-4.1H24v7.8h11a9.4 9.4 0 0 1-4.1 6.2v5.1h6.6c3.9-3.6 6.1-8.8 6.1-15Z" />
        <path fill="#34A853" d="M24 44c5.5 0 10.1-1.8 13.5-4.9l-6.6-5.1c-1.8 1.2-4.1 2-6.9 2-5.3 0-9.8-3.6-11.4-8.4H5.8v5.3A20 20 0 0 0 24 44Z" />
        <path fill="#FBBC05" d="M12.6 27.6a12 12 0 0 1 0-7.2v-5.3H5.8a20 20 0 0 0 0 17.8l6.8-5.3Z" />
        <path fill="#EA4335" d="M24 12c3 0 5.7 1 7.8 3.1l5.9-5.9C34.1 5.8 29.5 4 24 4A20 20 0 0 0 5.8 15.1l6.8 5.3C14.2 15.6 18.7 12 24 12Z" />
      </svg>
      <span>Masuk dengan Google</span>
    </Link>
  );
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
