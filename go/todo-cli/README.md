# Todo CLI (Go)

A todo list with the Go SDK (`github.com/mongorpc/mongorpc-go/v2`). Shows JWT sign-in, owner-based rules and an idempotent update.

```bash
export MONGORPC_TOKEN=$(node ../../infra/token.mjs alice)
go run .                 # interactive: list, add <text>, done <id>, delete <id>, exit
go run . add "Buy milk"  # or one command per run
go run . list
```

Start the server first: see the [main README](../../README.md).
