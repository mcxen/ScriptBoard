// swift-tools-version: 6.0
import PackageDescription

let package = Package(
    name: "Mirrorcam",
    platforms: [.macOS(.v12)],
    products: [.library(name: "Mirrorcam", type: .dynamic, targets: ["Mirrorcam"])],
    targets: [.target(name: "Mirrorcam")],
    swiftLanguageModes: [.v5]
)
