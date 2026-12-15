import type { Serwist } from 'serwist';
import { defaultCache } from '@serwist/next/worker';
import { CacheableResponsePlugin, ExpirationPlugin, NetworkFirst, Serwist as SerwistWorker } from 'serwist';

declare global {
  // Merge Serwist's worker APIs into the platform worker scope.
  // eslint-disable-next-line @typescript-eslint/no-empty-object-type
  interface WorkerGlobalScope extends Serwist {}
}

declare const self: WorkerGlobalScope & typeof globalThis & { __SW_MANIFEST: Array<string | { url: string; revision?: string | null }> };

const serwist = new SerwistWorker({
  precacheEntries: self.__SW_MANIFEST,
  skipWaiting: true,
  clientsClaim: true,
  navigationPreload: true,
  runtimeCaching: [
    ...defaultCache,
    {
      matcher: ({ url }) => url.pathname.startsWith('/api/v1/lookup'),
      handler: new NetworkFirst({
        cacheName: 'lookup-public-v1',
        plugins: [new CacheableResponsePlugin({ statuses: [200] }), new ExpirationPlugin({ maxEntries: 100, maxAgeSeconds: 300 })],
      }),
    },
  ],
});

serwist.addEventListeners();
