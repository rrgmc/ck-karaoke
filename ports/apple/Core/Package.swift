// swift-tools-version: 6.0
import PackageDescription

// The Go core for Swift. **Run `ports/apple/core.sh` first**: it builds the library in `Frameworks`.
let package = Package(
    name: "CKCore",
    platforms: [.iOS(.v17), .macOS(.v14)],
    products: [.library(name: "CKCore", targets: ["CKCore"])],
    targets: [
        .binaryTarget(name: "CKCoreC", path: "Frameworks/CKCoreC.xcframework"),
        .target(
            name: "CKCore",
            dependencies: ["CKCoreC"],
            // What Go's standard library calls: DNS, the certificates and the time zone.
            linkerSettings: [
                .linkedLibrary("resolv"), .linkedFramework("Security"), .linkedFramework("CoreFoundation"),
            ]),
        .testTarget(name: "CKCoreTests", dependencies: ["CKCore"]),
    ],
    swiftLanguageModes: [.v6]
)
