# MongoRPC examples

Runnable examples for [MongoRPC](https://github.com/mongorpc/mongorpc) v2, the open-source API layer for MongoDB, in every SDK. They share one database (`examples`), one set of [security rules](infra/rules.yaml) and JWT sign-in, so data you add from one example shows up in the others.

| Example | SDK | Shows |
|---|---|---|
| [ts/browser-todo](ts/browser-todo) | `@mongorpc/client` | Browser app over the Connect protocol: offline cache in IndexedDB, writes queued while offline, live query |
| [ts/node-cli](ts/node-cli) | `@mongorpc/client` | Todo CLI in Node: CRUD, owner rules, idempotent update |
| [ts/admin-script](ts/admin-script) | `@mongorpc/client` | Collections and indexes with the admin client |
| [go/todo-cli](go/todo-cli) | `mongorpc-go/v2` | Todo CLI: CRUD, owner rules, idempotent update |
| [go/chat-stream](go/chat-stream) | `mongorpc-go/v2` | Terminal chat on a resumable `Watch` that catches up after a restart |
| [go/admin-tools](go/admin-tools) | `mongorpc-go/v2` | Collections, indexes and a unique constraint with the admin client |
| [dart/console_crud](dart/console_crud) | `mongorpc_dart` | Insert and sorted find from Dart (same API in Flutter) |
| [swift/CLI](swift/CLI) | `mongorpc-swift` | Insert and find from Swift |
| [mcp](mcp) | none | Let Claude and other AI agents query the database through the same rules |

The Kotlin SDK has a quickstart in its [README](https://github.com/mongorpc/mongorpc-kt#use); its Maven Central release is pending.

## 1. Start MongoDB and MongoRPC

```bash
docker compose -f infra/docker-compose.yml up -d
```

This runs MongoDB as a single-node replica set (needed for change streams and idempotent writes) and `ghcr.io/mongorpc/mongorpc:2` on `localhost:50051` with:

- JWT sign-in (`--jwt-secret`), admin credentials for the admin examples, and [infra/rules.yaml](infra/rules.yaml)
- CORS for the browser example's dev server (`http://localhost:5173`)
- the MCP endpoint at `/mcp`

The examples write dates, which need server **2.0.1** or later. Until 2.0.1 is released, build the server from `main` (`go build -o mongorpc ./cmd/server` in [mongorpc/mongorpc](https://github.com/mongorpc/mongorpc)) and run it with the same settings as the compose file, as [CI does](.github/workflows/ci.yml).

The secrets in the compose file are for local development only.

## 2. Get a token

Apps sign users in with their identity provider (Auth0, Clerk, Firebase Auth, Supabase Auth, Cognito, your own backend) and pass the JWT to MongoRPC, which verifies it. For the examples, mint one with the same secret as the server:

```bash
export MONGORPC_TOKEN=$(node infra/token.mjs alice)
```

The token's `sub` (`alice`) is `auth.userId` in the rules. Mint one for `bob` too and you will see that bob cannot read alice's todos.

## 3. Run an example

```bash
(cd go/admin-tools && go run .)                       # create indexes, seed a product
(cd go/todo-cli && go run . add "Try MongoRPC" && go run . list)
(cd ts/node-cli && npm install && npm start -- list)
(cd ts/browser-todo && npm install && npm run dev)    # open http://localhost:5173
(cd dart/console_crud && dart run)
(cd swift/CLI && swift run)
```

Every example reads `MONGORPC_ADDRESS` (default `localhost:50051`) and `MONGORPC_TOKEN`; the admin examples read `MONGORPC_ADMIN_KEY` and `MONGORPC_ADMIN_SECRET`.

## About the rules

[infra/rules.yaml](infra/rules.yaml) gives each user their own todos: reads are checked per document (`existing.owner == auth.userId`) and creates must set `owner` to the caller. Update and delete rules in server 2.0 see the request, not the stored document, so they only require a signed-in user and forbid changing `owner`. See the [rules docs](https://mongorpc.github.io/docs/auth-and-rules/).

## Tests

[e2e/run.sh](e2e/run.sh) runs the non-interactive examples, checks that rules keep users apart, and calls the Connect JSON API and the MCP endpoint. CI runs it on every pull request and weekly against the server's `main` branch.

## Docs

[mongorpc.github.io/docs](https://mongorpc.github.io/docs/)
