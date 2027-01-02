import Foundation

/// The folder that holds the song list, the favorites and the preferences. **It is the one of the web-based
/// app with the same ID**, so an update finds what is in it.
enum DataFolder {
    static let standard = URL.applicationSupportDirectory
        .appending(path: name(forApp: Bundle.main.bundleIdentifier ?? "ck-native"), directoryHint: .isDirectory)

    /// On a phone the parent folder belongs to one app, so the name is always the same. **On the Mac every
    /// program shares the parent folder.** Only the released apps open the folders with somebody's favorites,
    /// and every other ID has a folder of its own.
    static func name(forApp id: String) -> String {
        #if os(macOS)
        switch id {
        case "com.rrgmc.ckkaraoke": "CK Karaoke"
        case "com.rrgmc.ckqueueremote": "CK Queue Remote"
        default: id
        }
        #else
        "ckkaraoke"
        #endif
    }
}
