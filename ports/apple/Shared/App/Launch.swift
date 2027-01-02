import CKCore
import Foundation

/// What a trial build can be started with. Any other build ignores all of it.
///
/// | Argument | Does |
/// |---|---|
/// | `-address <address>` | looks for the machine there. **Without it the app searches the network** |
/// | `-folder <name>` | keeps its data in a folder of that name among the caches, and not where it always is |
/// | `-songs <file>` | opens the app over that song list: a path, a file in the data folder, or `demo` for the demo's songs as a list that stays. The app then has a folder that starts empty, unless `-folder` names one, and the address of this device, where nothing answers |
/// | `-songs-row <row>` | opens that song list at that row |
/// | `-long-list <songs>` | opens a list of that many invented songs, such as 11000, in a Release build too |
/// | `-long-list-page <songs>` | reads that many songs at a time, and not all at once |
/// | `-long-list-row <row>` | opens the long list at that row |
/// | `-core-check` | runs the Go core with the machine on the network, and shows each step and then the songs |
/// | `-core-check demo` | does it in the demo, without the network |
/// | `-core-songs <file>` | shows the songs of that song list file in the data folder, or of the `demo` |
/// | `-stage <state>` | shows a state of the first start that needs a machine; see `Stage` |
/// | `-gallery <page>` | opens one page of the gallery, or its list for a name that is no page |
/// | `-dark YES` | is dark, whatever the system says |
/// | `-largest-text YES` | has the largest text, whatever the system says |
///
/// The last four are for debug builds.
///
/// **A test or a picture always passes `-address`**, so that nothing searches the network by accident.
@MainActor enum Launch {
    /// The app itself, or none when something else was asked for.
    static func app() -> AppModel? {
        #if DEBUG
        if isUnitTest || galleryPage != nil || UserDefaults.standard.string(forKey: "gallery-pictures") != nil {
            return nil
        }
        if let stage = value(after: "-stage").flatMap(Stage.init) { return stage.app }
        #endif
        #if CK_TRIAL
        if longList != nil || coreCheck != nil { return nil }
        let songs = value(after: "-songs")
        let address = value(after: "-address") ?? (songs == nil ? "" : nowhere)
        let folder = value(after: "-folder").map { URL.cachesDirectory.appending(path: "trial-\($0)") }
        let row = number("songs-row") ?? 0
        return AppModel(network: address.isEmpty ? LocalNetwork() : nil) {
            guard let songs else {
                return try await open(folder: folder ?? DataFolder.standard, address: address)
            }
            let home = folder ?? URL.cachesDirectory.appending(path: "trial-songs")
            if folder == nil { try? FileManager.default.removeItem(at: home) }
            let session = try await open(folder: home, address: address)
            if try await !session.songList().ready {
                try await session.take(songs, folder: home)
                // In every language, and not in the one that a new installation begins with.
                try await session.keepPlace(request: BrowseRequest(mode: .songs), row: row)
            }
            return session
        }
        #else
        return AppModel(network: LocalNetwork()) { try await open(folder: DataFolder.standard, address: "") }
        #endif
    }

    /// An address of this device where nothing answers, in place of a search.
    nonisolated static let nowhere = "127.0.0.1:9"

    private static func open(folder: URL, address: String) async throws -> Session {
        try await Session.open(
            .thisDevice(backend: AppVariant.current == .queueRemote ? .queue : .unit, folder: folder, address: address))
    }

    #if CK_TRIAL || DEBUG
    private static func value(after name: String) -> String? {
        let arguments = ProcessInfo.processInfo.arguments
        return arguments.firstIndex(of: name).flatMap { arguments.dropFirst($0 + 1).first }
    }
    #endif

    #if CK_TRIAL
    static let longList = number("long-list")
    static let longListPage = number("long-list-page")
    static let longListRow = number("long-list-row")

    /// The check of the Go core, if one is asked for.
    static let coreCheck: CoreCheck? = {
        if let source = value(after: "-core-songs") {
            return CoreCheck(source: source == "demo" ? .demo : .file(source), isOnlyTheList: true)
        }
        guard ProcessInfo.processInfo.arguments.contains("-core-check") else { return nil }
        return CoreCheck(source: value(after: "-core-check") == "demo" ? .demo : .machine, isOnlyTheList: false)
    }()

    private static func number(_ name: String) -> Int? {
        let number = UserDefaults.standard.integer(forKey: name)
        return number > 0 ? number : nil
    }
    #endif

    #if DEBUG
    static let galleryPage = UserDefaults.standard.string(forKey: "gallery")
    static let isDark = UserDefaults.standard.bool(forKey: "dark")
    static let hasLargestText = UserDefaults.standard.bool(forKey: "largest-text")
    static let isUnitTest = ProcessInfo.processInfo.environment["XCTestConfigurationFilePath"] != nil
    #endif
}

#if CK_TRIAL
extension Session {
    /// Takes the song list that `-songs` names.
    fileprivate func take(_ name: String, folder: URL) async throws {
        guard name == "demo" else {
            let file = name.hasPrefix("/") ? URL(filePath: name) : DataFolder.standard.appending(path: name)
            _ = try await importSongs(path: file.path(percentEncoded: false))
            return
        }
        try await startDemo()
        let copy = try await SongListFile.copied(folder.appending(path: "demo/song.db"))
        defer { try? FileManager.default.removeItem(at: copy) }
        try await stopDemo()
        _ = try await importSongs(path: copy.path(percentEncoded: false))
    }
}
#endif
