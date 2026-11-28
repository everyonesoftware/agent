'use strict';

// Returning browsers may still have the old worker registered at this URL.
// Activate even with old tabs open, but do not intercept requests or reload them.
self.addEventListener('install', event => {
  event.waitUntil(self.skipWaiting());
});

self.addEventListener('activate', event => {
  event.waitUntil((async () => {
    const names = await caches.keys();
    await Promise.all(names.filter(name => name.startsWith('agent-pwa-offline-')).map(name => caches.delete(name)));
    await self.registration.unregister();
  })());
});
