#!/bin/bash

# Kill background jobs on exit
trap "trap - SIGTERM && kill -- -$$" SIGINT SIGTERM EXIT

echo "🚀 Starting E2E Tests..."

# 0. Build & Start Server
echo "📦 Building Server..."
cd ../../
go build -o bin/mongorpc-server ./cmd/server/main.go
if [ $? -ne 0 ]; then
    echo "❌ Server build failed"
    exit 1
fi
echo "✅ Server built"

# Start server in background
./bin/mongorpc-server --address 127.0.0.1:50059 --admin-key secret --admin-secret secret --mongodb-uri "mongodb://root:password@localhost:27017/?directConnection=true&authSource=admin" --metrics-address :9099 --rules $(pwd)/examples/todo-app/rules.yaml &
SERVER_PID=$!
echo "🟢 Server started (PID: $SERVER_PID)"
sleep 10

# 1. Admin Setup
echo "🔧 Running Admin Setup..."
cd examples/todo-app/admin
go run main.go
if [ $? -ne 0 ]; then
    echo "❌ Admin setup failed"
    exit 1
fi
echo "✅ Admin setup complete"

# 2. Clients
echo "👥 Starting Clients..."

# Client A (Go)
cd ../client-go
go run main.go &
CLIENT_A_PID=$!

# Client B (TS)
cd ../client-ts
npm start &
CLIENT_B_PID=$!

# Client C (Dart)
cd ../client-dart
dart bin/main.dart &
CLIENT_C_PID=$!

# Wait for clients (Client A is the verifier)
wait $CLIENT_A_PID
EXIT_CODE=$?

echo "🏁 E2E Tests Finished (Exit Code: $EXIT_CODE)"
exit $EXIT_CODE
