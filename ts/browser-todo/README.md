# Offline-first todos (browser)

A todo app that talks to MongoRPC straight from the browser and keeps working offline.

- `@mongorpc/client` uses the Connect protocol over `fetch`; the server allows this origin with `--cors-origins http://localhost:5173`.
- `offline: { store: indexedDBStore(...) }` caches results in IndexedDB. The list renders from the cache at once, and adds, ticks and deletes made offline appear immediately and are sent in order, with idempotency keys, when the connection returns.
- `onQuerySnapshot` keeps the list live on a resumable change stream, so todos added from the CLIs show up here too.

```bash
npm install
npm run dev
```

Open http://localhost:5173 and paste a token from `node ../../infra/token.mjs alice`. Then set DevTools to Offline, add and tick a few todos, and go back online.

Set `VITE_MONGORPC_URL` to point at another server.
