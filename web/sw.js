// Keeps the game for playing without a connection. The Makefile fills in the
// version, so every release has a cache of its own; the new one is fetched
// in the background and played from the next start on.
const VERSION = "@VERSION@";
const CACHE = "worlds-" + VERSION;
const FILES = [
  "./", "manifest.webmanifest", "icon-180.png", "icon-192.png", "icon-512.png",
  "wasm_exec.js?v=" + VERSION, "worlds.wasm?v=" + VERSION,
];

self.addEventListener("install", (e) => {
  e.waitUntil((async () => {
    const cache = await caches.open(CACHE);
    // Files with the version in their address can't be stale; ask anew for
    // the others.
    await cache.addAll(FILES.map((f) => new Request(f, { cache: f.includes("?v=") ? "default" : "reload" })));
    await self.skipWaiting();
  })());
});

self.addEventListener("activate", (e) => {
  e.waitUntil((async () => {
    for (const k of await caches.keys()) {
      if (k.startsWith("worlds-") && k !== CACHE) await caches.delete(k);
    }
  })());
});

self.addEventListener("fetch", (e) => {
  if (e.request.method !== "GET" || !e.request.url.startsWith(self.registration.scope)) return;
  e.respondWith((async () => {
    const cache = await caches.open(CACHE);
    return (await cache.match(e.request, { ignoreSearch: e.request.mode === "navigate" })) || fetch(e.request);
  })());
});
