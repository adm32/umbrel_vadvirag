// Vadvirág Pult – net nélkül is megnyílik: a legutóbbi oldalt adja vissza, ha a szerver nem válaszol.
const C = 'pult-1';
// már az első megnyitáskor elteszi az oldalt, ne csak a másodiknál
self.addEventListener('install', e => { self.skipWaiting(); e.waitUntil(fetch('/pult').then(async r => { if (r.ok && !r.redirected) await (await caches.open(C)).put('/pult', r); }).catch(() => {})); });
self.addEventListener('activate', e => e.waitUntil(self.clients.claim()));
self.addEventListener('fetch', e => {
  const u = new URL(e.request.url);
  if (e.request.method !== 'GET' || u.pathname !== '/pult') return;
  e.respondWith((async () => {
    const c = await caches.open(C), old = await c.match('/pult');
    const net = fetch(e.request).then(r => { if (r.ok && !r.redirected && r.type === 'basic') c.put('/pult', r.clone()); return r.status >= 500 && old ? old.clone() : r; });
    if (!old) return net;
    return Promise.race([net.catch(() => old), new Promise(ok => setTimeout(() => ok(old), 4000))]);
  })());
});
