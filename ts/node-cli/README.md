# Todo CLI (Node)

The todo list with `@mongorpc/client` in Node. The client speaks the Connect protocol over `fetch`, so the same code runs in Deno, Bun and edge runtimes.

```bash
npm install
export MONGORPC_TOKEN=$(node ../../infra/token.mjs alice)
npm start                       # interactive
npm start -- add "Buy milk"     # or one command per run
```
