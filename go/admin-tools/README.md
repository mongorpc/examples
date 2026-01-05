# MongoRPC Go Admin Tools

A script demonstrating how to use the Admin SDK to manage database schema and indexes.

## Usage

1. **Install dependencies**
   ```bash
   go mod tidy
   ```

2. **Run the Admin Script**
   ```bash
   go run main.go
   ```

3. **What it does**
   - Connects using `MONGORPC_ADMIN_KEY`
   - Drops/Creates `products` collection
   - Creates a unique index on `sku`
   - Verifies the unique constraint by attempting duplicate insertion
