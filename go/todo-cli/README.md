# MongoRPC Go Todo CLI

A simple CLI application demonstrating standard CRUD operations using the MongoRPC Go Client.

## Prerequisites
- MongoRPC Server running (see `../../infra`)

## Usage

1. **Install dependencies**
   ```bash
   go mod tidy
   ```

2. **Run the CLI**
   ```bash
   go run main.go
   ```

3. **Commands**
   - `list`: Show all todos
   - `add <text>`: Create a new todo
   - `done <id>`: Mark a todo as completed
   - `delete <id>`: Delete a todo
