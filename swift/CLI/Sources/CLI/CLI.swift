// MongoRPC quickstart in Swift: add a note and list the latest ones.
//
//   export MONGORPC_TOKEN=$(node ../../infra/token.mjs alice)
//   swift run
import Foundation
import MongoRPC

@main
struct CLI {
    static func main() async {
        let env = ProcessInfo.processInfo.environment
        guard let token = env["MONGORPC_TOKEN"], !token.isEmpty else {
            print("Set MONGORPC_TOKEN, for example: export MONGORPC_TOKEN=$(node ../../infra/token.mjs alice)")
            exit(1)
        }
        let (host, port) = hostAndPort(env["MONGORPC_ADDRESS"] ?? "localhost:50051")

        let client = MongoRPC(host: host, port: port, token: token)
        defer { client.close() }
        let notes = client.database("examples").collection("notes")

        do {
            let id = try await notes.insertOne([
                "title": "Hello from Swift",
                "createdAt": Int(Date().timeIntervalSince1970),
            ])
            print("Added note \(id ?? "?")")

            print("Notes:")
            for note in try await notes.find([:], limit: 5) {
                print("  - \(note["title"] as? String ?? "untitled")")
            }
        } catch {
            print("Error: \(error)")
            exit(1)
        }
    }

    static func hostAndPort(_ address: String) -> (String, Int) {
        let parts = address.split(separator: ":")
        return (String(parts.first ?? "localhost"), Int(parts.last ?? "") ?? 50051)
    }
}
