# Chat stream (Go)

A terminal chat room on a resumable `Watch`. Run it in two terminals as different users and type away.

```bash
export MONGORPC_TOKEN=$(node ../../infra/token.mjs alice)
go run .
```

The latest resume token is saved to `.resume-token` once each message is printed. Quit, let someone else post, and start it again: it catches up on what you missed, then continues live. If you were away longer than the oplog keeps history, the server answers with a `resync` and the client starts from now.
