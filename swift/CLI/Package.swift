// swift-tools-version: 6.2

import PackageDescription

let package = Package(
    name: "CLI",
    platforms: [.macOS(.v13)],
    dependencies: [
        .package(url: "https://github.com/mongorpc/mongorpc-swift.git", from: "2.0.0"),
    ],
    targets: [
        .executableTarget(
            name: "CLI",
            dependencies: [.product(name: "MongoRPC", package: "mongorpc-swift")],
            path: "Sources/CLI"
        ),
    ]
)
