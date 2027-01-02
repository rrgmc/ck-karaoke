import Foundation

/// What a trial build can be started with. Any other build ignores all of it.
///
/// | Argument | Does |
/// |---|---|
/// | `-long-list <songs>` | opens a list of that many invented songs, such as 11000, in a Release build too |
/// | `-long-list-page <songs>` | reads that many songs at a time, and not all at once |
/// | `-long-list-row <row>` | opens the long list at that row |
/// | `-core-check` | runs the Go core with the machine on the network, and shows each step and then the songs |
/// | `-core-check demo` | does it in the demo, without the network |
/// | `-core-songs <file>` | shows the songs of that song list file in the data folder, or of the `demo` |
/// | `-gallery <page>` | opens one page of the gallery, or its list for a name that is no page |
/// | `-dark YES` | is dark, whatever the system says |
/// | `-largest-text YES` | has the largest text, whatever the system says |
///
/// The last three are for debug builds.
@MainActor enum Launch {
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

    private static func value(after name: String) -> String? {
        let arguments = ProcessInfo.processInfo.arguments
        return arguments.firstIndex(of: name).flatMap { arguments.dropFirst($0 + 1).first }
    }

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
