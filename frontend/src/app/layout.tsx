import type { Metadata } from 'next';
import './globals.css';

export const metadata: Metadata = {
  title: 'CekAman',
  description: 'Periksa reputasi rekening, nomor, dan domain sebelum bertransaksi.',
  icons: {
    icon: [{ url: '/icon.svg', type: 'image/svg+xml' }],
  },
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return <html lang="id"><body>{children}</body></html>;
}
