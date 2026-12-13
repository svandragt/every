const key = "every-v4";
self.oninstall = (e) =>
  e.waitUntil(
    caches
      .open(key)
      .then((c) =>
        c.addAll([
          "/",
          "/every.js",
          "/every.css",
          "/icon.png",
          "/manifest.webmanifest",
        ]),
      ),
  );
self.onactivate = (e) => e.waitUntil(self.clients.claim());
self.onfetch = (e) => {
  if (e.request.method === "GET" && new URL(e.request.url).pathname != "/api")
    e.respondWith(
      fetch(e.request)
        .then(async (r) => {
          if (r.ok) await (await caches.open(key)).put(e.request, r.clone());
          return r;
        })
        .catch(() => caches.match(e.request)),
    );
};
