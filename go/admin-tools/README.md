# Admin tools (Go)

Sets up the `examples` database with the admin client: an index on `todos{owner, createdAt}` for the rules, and a `products` collection with a unique `sku` index and a seeded product.

```bash
go run .
```

Admin credentials (`MONGORPC_ADMIN_KEY`, `MONGORPC_ADMIN_SECRET`; the compose file's dev defaults are used if unset) bypass security rules. Use them in back-office scripts and servers only.
