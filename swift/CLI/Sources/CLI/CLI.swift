import Foundation
import MongoRPC

@main
struct CLI {
    static func main() async {
        print("🚀 MongoRPC Swift CLI")

        let client = MongoRPCClient(address: "localhost:50051")
        defer { try? client.close() }

        let db = client.database("example_db")
        let col = db.collection("notes")

        do {
            // 1. Insert
            print("✨ Creating note...")
            let doc: [String: Any] = ["title": "Swift Demo", "content": "Hello from Swift!", "createdAt": Int(Date().timeIntervalSince1970)]
            let res = try await col.insertOne(doc)
            print("   Note created with ID: \(res)")

            // 2. List
            print("📋 Listing notes:")
            let notes = try await col.find([:], limit: 5)
            
            if notes.isEmpty {
                 print("   No notes found.")
            }

            for note in notes {
                let title = note["title"]?.stringValue ?? "Untitled"
                // Handle AnyBSON conversion safely, adjusting for however AnyBSON is implemented
                // Assuming stringValue or similar accessor
                print("   - \(title)")
            }

        } catch {
            print("❌ Error: \(error)")
        }
    }
}
