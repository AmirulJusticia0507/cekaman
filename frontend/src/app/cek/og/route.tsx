import { ImageResponse } from 'next/og';
import type { NextRequest } from 'next/server';
import { fetchPublicLookup, type RiskLevel } from '../../../lib/lookup/server';

export const runtime = 'nodejs';
export const dynamic = 'force-dynamic';

const RISK_STYLE: Record<
  RiskLevel,
  { bg: string; border: string; badgeBg: string; accent: string; label: string; headline: string }
> = {
  RED: {
    bg: '#fff5f4',
    border: '#f0c5c1',
    badgeBg: '#fbe1de',
    accent: '#ae302a',
    label: 'TERINDIKASI PENIPUAN',
    headline: 'Waspada sebelum bertransaksi',
  },
  YELLOW: {
    bg: '#fffbef',
    border: '#ead7a3',
    badgeBg: '#f8edc9',
    accent: '#8a6414',
    label: 'BELUM ADA DATA TERVERIFIKASI',
    headline: 'Belum ditemukan laporan terverifikasi',
  },
  GREEN: {
    bg: '#f2faf5',
    border: '#c1e0ce',
    badgeBg: '#dff2e9',
    accent: '#176b50',
    label: 'TERVERIFIKASI DI CEKAMAN',
    headline: 'Status terverifikasi di CekAman',
  },
};

const ENTITY_LABELS = {
  BANK_ACCOUNT: 'REKENING BANK',
  EWALLET: 'E-WALLET',
  PHONE_WA: 'TELEPON / WHATSAPP',
  URL_DOMAIN: 'DOMAIN / TAUTAN',
} as const;

export async function GET(request: NextRequest) {
  const q = request.nextUrl.searchParams.get('q') ?? '';
  const provider = request.nextUrl.searchParams.get('provider') ?? undefined;
  const summary = q.trim() ? await fetchPublicLookup(q, provider) : null;

  const risk: RiskLevel = summary?.riskLevel ?? 'YELLOW';
  const style = RISK_STYLE[risk];
  const entityLabel = summary ? ENTITY_LABELS[summary.entityType] : 'PEMERIKSAAN RISIKO';
  const valueText = summary?.normalizedValue ?? 'CekAman';
  const subline = summary
    ? summary.verifiedReportCount > 0
      ? `${summary.verifiedReportCount} laporan terverifikasi`
      : 'Data belum ditemukan bukan jaminan aman'
    : 'Periksa rekening, nomor telepon, dan tautan sebelum transfer';

  return new ImageResponse(
    (
      <div
        style={{
          width: '100%',
          height: '100%',
          display: 'flex',
          flexDirection: 'column',
          justifyContent: 'space-between',
          padding: '56px 64px',
          background: '#f4f7f4',
          color: '#142820',
          fontFamily: 'Arial, Helvetica, sans-serif',
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 16 }}>
            <div
              style={{
                width: 56,
                height: 56,
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                borderRadius: 16,
                background: '#dff2e9',
                color: '#176b50',
                fontSize: 20,
                fontWeight: 800,
              }}
            >
              CA
            </div>
            <div style={{ fontSize: 28, fontWeight: 800 }}>CekAman</div>
          </div>
          <div
            style={{
              padding: '10px 20px',
              borderRadius: 999,
              background: style.badgeBg,
              color: style.accent,
              fontSize: 18,
              fontWeight: 800,
              letterSpacing: '0.06em',
            }}
          >
            {style.label}
          </div>
        </div>

        <div
          style={{
            display: 'flex',
            flexDirection: 'column',
            gap: 14,
            padding: '40px 44px',
            borderRadius: 28,
            border: `2px solid ${style.border}`,
            background: style.bg,
          }}
        >
          <div style={{ fontSize: 18, fontWeight: 700, color: '#687a71', letterSpacing: '0.08em' }}>
            {entityLabel}
            {summary?.providerCode ? ` · ${summary.providerCode}` : ''}
          </div>
          <div style={{ fontSize: 52, fontWeight: 800, letterSpacing: '-0.03em', wordBreak: 'break-all' }}>
            {valueText}
          </div>
          <div style={{ fontSize: 28, fontWeight: 700, color: style.accent }}>{style.headline}</div>
          <div style={{ fontSize: 22, color: '#52635a' }}>{subline}</div>
        </div>

        <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 18, color: '#687a71' }}>
          <span>Ringkasan publik CekAman</span>
          <span>cekaman</span>
        </div>
      </div>
    ),
    {
      width: 1200,
      height: 630,
      headers: {
        'Cache-Control': 'no-store, max-age=0',
      },
    },
  );
}
