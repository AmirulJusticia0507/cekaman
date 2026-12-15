'use client';

import Script from 'next/script';
import { useCallback, useEffect, useRef, useState } from 'react';

type RecaptchaOptions = {
  sitekey: string;
  callback: (token: string) => void;
  'expired-callback': () => void;
  'error-callback': () => void;
};

declare global {
  interface Window {
    grecaptcha?: {
      ready(callback: () => void): void;
      render(container: HTMLElement, options: RecaptchaOptions): number;
      reset(widgetId?: number): void;
    };
  }
}

export default function RecaptchaCheckbox({
  siteKey,
  onToken,
  resetSignal,
}: {
  siteKey: string;
  onToken: (token: string) => void;
  resetSignal: number;
}) {
  const containerRef = useRef<HTMLDivElement>(null);
  const widgetIdRef = useRef<number | null>(null);
  const onTokenRef = useRef(onToken);
  const [loadError, setLoadError] = useState(false);
  onTokenRef.current = onToken;

  const renderWidget = useCallback(() => {
    const grecaptcha = window.grecaptcha;
    const container = containerRef.current;
    if (!siteKey || !grecaptcha || !container || widgetIdRef.current !== null) return;

    grecaptcha.ready(() => {
      if (!container.isConnected || widgetIdRef.current !== null || !window.grecaptcha) return;
      widgetIdRef.current = window.grecaptcha.render(container, {
        sitekey: siteKey,
        callback: (token) => onTokenRef.current(token),
        'expired-callback': () => onTokenRef.current(''),
        'error-callback': () => {
          setLoadError(true);
          onTokenRef.current('');
        },
      });
    });
  }, [siteKey]);

  useEffect(() => {
    renderWidget();
  }, [renderWidget]);

  useEffect(() => {
    onTokenRef.current('');
    if (widgetIdRef.current !== null && window.grecaptcha) {
      window.grecaptcha.reset(widgetIdRef.current);
    }
  }, [resetSignal]);

  if (!siteKey) {
    return <p className="captcha-message" role="status">Verifikasi CAPTCHA belum dikonfigurasi.</p>;
  }

  return (
    <div className="captcha-field" aria-label="Verifikasi keamanan Google reCAPTCHA">
      <Script
        src="https://www.google.com/recaptcha/api.js?render=explicit"
        strategy="afterInteractive"
        onReady={() => {
          setLoadError(false);
          renderWidget();
        }}
        onError={() => {
          setLoadError(true);
          onTokenRef.current('');
        }}
      />
      <div ref={containerRef} />
      {loadError && <p className="captcha-message" role="alert">Google reCAPTCHA tidak dapat dimuat. Periksa kunci dan koneksi, lalu muat ulang halaman.</p>}
    </div>
  );
}
