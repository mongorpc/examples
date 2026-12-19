# Query MongoDB from an AI agent (MCP)

MongoRPC serves a [Model Context Protocol](https://modelcontextprotocol.io) endpoint at `/mcp` when started with `--mcp` (the [infra](../infra) compose file turns it on). Agents get `find`, `count`, `aggregate` and `list_collections` tools, plus insert, update and delete with `--mcp-allow-writes`. Every tool call goes through the same JWT check and security rules as the SDKs, so an agent holding Alice's token sees exactly what Alice sees.

## Connect Claude Code

```bash
export MONGORPC_TOKEN=$(node ../infra/token.mjs alice)
claude mcp add --transport http mongorpc http://localhost:50051/mcp \
  --header "Authorization: Bearer $MONGORPC_TOKEN"
```

Then ask, for example: *"Using mongorpc, list my open todos in the examples database."*

## Other clients

Any client that speaks Streamable HTTP works. For a JSON config (Claude Desktop, Cursor, VS Code and others), point it at the URL and pass the header:

```json
{
  "mcpServers": {
    "mongorpc": {
      "type": "http",
      "url": "http://localhost:50051/mcp",
      "headers": { "Authorization": "Bearer <token from infra/token.mjs>" }
    }
  }
}
```

## Try it with curl

```bash
curl -s http://localhost:50051/mcp \
  -H "Authorization: Bearer $MONGORPC_TOKEN" \
  -H 'Content-Type: application/json' -H 'Accept: application/json, text/event-stream' \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"find","arguments":{"database":"examples","collection":"todos","filter":{"done":false}}}}'
```

## Good practice

- Give agents a short-lived token for the user they act for (`node ../infra/token.mjs alice --ttl 900`), never the admin key: admins bypass rules.
- Leave writes off unless the agent needs them. Rules still apply to every write.
- `$where`, `$function` and `$accumulator` are always refused, so a prompt-injected agent cannot run code in MongoDB.

Full reference: [MCP docs](https://mongorpc.github.io/docs/mcp/).
