# MongoRPC Examples

This repository contains comprehensive examples for the MongoRPC ecosystem, demonstrating best practices for all supported Client SDKs.

## Directory Structure

### 🏗️ Infrastructure (`infra/`)
- **[docker-compose.yml](infra/docker-compose.yml)**: Valid MongoDB Replica Set + MongoRPC Server setup.
- **[rules.yaml](infra/rules.yaml)**: Sample security rules configuration.

### 🐹 Go (`go/`)
- **[Todo CLI](go/todo-cli)**: Standard CRUD operations (`mongorpc-go`).
- **[Chat Stream](go/chat-stream)**: Real-time messaging using `OnQuerySnapshot`.
- **[Admin Tools](go/admin-tools)**: Schema & Index management using `AdminClient`.

### 🟦 TypeScript / Node.js (`ts/`)
- **[Node CLI](ts/node-cli)**: Interactive CLI for task management (`mongorpc-js`).
- **[Admin Script](ts/admin-script)**: Administrative automation script.

### 🎯 Dart (`dart/`)
- **[Console CRUD](dart/console_crud)**: Simple CRUD demonstration (`mongorpc_dart`).

### 🐦 Swift (`swift/`)
- **[CLI Tool](swift/CLI)**: Command-line interface for database operations (`mongorpc-swift`).

## Prerequisites
1. **Start Infrastructure**:
   ```bash
   cd infra
   docker-compose up -d
   ```
2. **Follow language-specific READMEs** in each subdirectory.
