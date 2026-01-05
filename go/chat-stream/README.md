# MongoRPC Go Chat Stream

A real-time chat CLI demonstrating `OnQuerySnapshot`.

## Usage

1. **Install dependencies**
   ```bash
   go mod tidy
   ```

2. **Run the Chat Client**
   Open multiple terminal windows and run:
   ```bash
   go run main.go Alice
   ```
   ```bash
   go run main.go Bob
   ```

3. **Chat!**
   Type a message and press Enter. It will appear instantly in all connected clients.
