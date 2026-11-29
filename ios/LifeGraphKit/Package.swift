// swift-tools-version:5.9
import PackageDescription

let package = Package(
    name: "LifeGraphKit",
    platforms: [.iOS(.v17), .macOS(.v14)],
    products: [.library(name: "LifeGraphKit", targets: ["LifeGraphKit"])],
    targets: [
        .target(name: "LifeGraphKit"),
        .testTarget(name: "LifeGraphKitTests", dependencies: ["LifeGraphKit"]),
    ]
)
