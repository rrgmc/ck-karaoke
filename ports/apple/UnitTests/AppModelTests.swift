import CKCore
import XCTest

@testable import CKKaraoke

/// The app model over what a test tells it, and over a real session in the demo. **No test searches the network**:
/// each session gets an address of this computer where nothing answers.
@MainActor
final class AppModelTests: XCTestCase {
    private var folder = URL.temporaryDirectory

    override func setUp() async throws { folder = URL.temporaryDirectory.appending(path: UUID().uuidString) }
    override func tearDown() async throws { try? FileManager.default.removeItem(at: folder) }

    private func until(_ what: String, line: UInt = #line, _ holds: () -> Bool) async throws {
        for _ in 0..<2000 where !holds() { try await Task.sleep(for: .milliseconds(10)) }
        XCTAssertTrue(holds(), what, line: line)
    }

    // MARK: Without a session

    private func staged(away: Duration = .milliseconds(50)) -> AppModel {
        let app = AppModel(languages: ["en"], waits: .init(away: away)) { throw CancellationError() }
        app.stage([.songList(SongList(ready: true))])
        return app
    }

    private let lost = Connection(address: "192.0.2.7", reason: .unreachable, said: "Device unreachable")

    func testALostMachineIsWorthAWordAfterAMoment() async throws {
        let app = staged()
        app.hear(.connection(Connection(online: true)))
        XCTAssertNil(app.gap)
        app.hear(.connection(lost))
        XCTAssertNil(app.gap, "an app that comes back is offline for a second")
        try await until("it is said") { app.gap == .lost(reason: "Device unreachable", detail: nil) }
        XCTAssertTrue(app.isLost)
        app.hear(.connection(Connection(online: true)))
        XCTAssertNil(app.gap)
    }

    func testAMachineThatNeverAnsweredIsTriedFirst() async throws {
        let app = staged()
        app.hear(.connection(lost))
        XCTAssertEqual(app.gap, .trying("Device unreachable"))
        try await until("it is said") { app.isLost }
        app.comeBack()
        XCTAssertEqual(app.gap, .trying("Device unreachable"), "what was said is old")
    }

    func testASearchHasLostNothing() async throws {
        let app = staged(away: .zero)
        app.hear(.connection(Connection(reason: .searching, said: "Looking")))
        try await Task.sleep(for: .milliseconds(100))
        XCTAssertEqual(app.gap, .trying("Looking"))
        app.networkIs(denied: true)
        XCTAssertTrue(app.isLost, "nothing will ever be found")
    }

    func testTheQueueHasNoLengthWhileTheMachineIsAway() {
        let app = staged()
        app.hear(.connection(Connection(online: true)))
        app.hear(.queue(QueueList(total: 3)))
        XCTAssertEqual(app.queueCount, 3)
        app.networkIs(denied: true)
        app.hear(.connection(lost))
        XCTAssertEqual(app.queueCount, 0)
    }

    func testWhatPlaysStaysForTheFirstMomentsOfAGap() {
        let app = staged()
        app.hear(.connection(Connection(online: true)))
        app.hear(.now(Now(online: true, hasSong: true, title: "Harbor")))
        app.hear(.connection(lost))
        app.hear(.now(Now()))
        app.hear(.queue(QueueList(offline: true)))
        XCTAssertNil(app.gap)
        XCTAssertEqual(app.control.playing(app.words).title, "Harbor")
    }

    func testAnotherSongListBeginsAtItsOwnPlace() {
        let app = staged()
        let first = app.screens
        app.screen = .queue
        app.hear(.songList(SongList(ready: true, songs: 7)))
        XCTAssertTrue(app.screens === first)
        app.hear(.songList(SongList(ready: true, demo: true)))
        XCTAssertFalse(app.screens === first)
        XCTAssertEqual(app.screen, .songs)
    }

    func testTheSongsTabGoesBackToItsList() {
        let app = staged()
        app.screen = .favorites
        app.screen = .now
        XCTAssertEqual(app.list, .favorites)
    }

    func testTheFirstStartSaysTheConnectionInItsPlace() {
        let app = staged()
        app.hear(.songList(SongList()))
        app.hear(.notice(Said(tone: .warn, text: "Device unreachable")))
        XCTAssertNil(app.notices.current)
        app.hear(.songList(SongList(ready: true)))
        app.hear(.notice(Said(tone: .warn, text: "Device unreachable")))
        XCTAssertEqual(app.notices.current, Notice(text: "Device unreachable", level: .now))
    }

    func testWhatPlays() {
        let words = Words()
        let control = ControlModel()
        XCTAssertEqual(control.playing(words).hint, "Queue a song to start")
        control.now = Now(next: "Harbor")
        XCTAssertEqual(control.playing(words).hint, "Up next: Harbor")
        control.now = Now(hasSong: true, title: "Harbor", artist: "Copper Lake", songID: "12", position: "1:05")
        let playing = control.playing(words)
        XCTAssertEqual(playing.number, "#12")
        XCTAssertEqual(playing.position, "1:05")
        XCTAssertNil(playing.hint)
    }

    // MARK: With a session

    private func opened(folder: URL? = nil) async -> AppModel {
        let folder = folder ?? self.folder
        let app = AppModel(languages: ["en"], waits: .init(place: .milliseconds(10))) {
            var options = SessionOptions.thisDevice(backend: .unit, folder: folder, address: "127.0.0.1:9")
            options.languages = ["en"]
            return try await Session.open(options)
        }
        await app.open()
        XCTAssertEqual(app.phase, .open)
        return app
    }

    /// The demo's songs as a file, which is what somebody imports.
    private func songListFile() async throws -> URL {
        let home = folder.appending(path: "other")
        let app = await opened(folder: home)
        await app.ask { try await $0.startDemo() }
        let copy = try await SongListFile.copied(home.appending(path: "demo/song.db"))
        await app.session?.close()
        return copy
    }

    func testTheDemoAndTheWayOut() async throws {
        let app = await opened()
        XCTAssertEqual(app.songList?.ready, false)
        await app.ask { try await $0.startDemo() }
        try await until("the demo") { app.app.demo && app.songList?.ready == true && app.connection.online }
        let demo = app.screens
        await app.ask { try await $0.stopDemo() }
        try await until("the first start") { !app.app.demo && app.songList?.ready == false }
        XCTAssertFalse(app.screens === demo)
        await app.session?.close()
    }

    func testLeavingAndComingBack() async throws {
        let app = await opened()
        await app.ask { try await $0.startDemo() }
        try await until("the demo") { app.connection.online }
        // Twice, and back before it is done. That the unit's connection closes is a test of the Go core.
        app.leave()
        await app.finishLeaving()
        app.comeBack()
        app.leave()
        async let done: Void = app.finishLeaving()
        app.comeBack()
        await done
        XCTAssertNil(app.gap)
        let now = await app.ask { try await $0.now() }
        XCTAssertEqual(now?.online, true)
        await app.session?.close()
    }

    func testAnAddressTypedByHand() async throws {
        let app = await opened()
        let problem = await app.connect(to: "two words")
        XCTAssertEqual(problem, "That is not an address.")
        let none = await app.connect(to: "127.0.0.1:10")
        XCTAssertNil(none)
        try await until("the address is kept") {
            app.preferences.address == "127.0.0.1:10" && app.connection.address == "127.0.0.1:10"
        }
        await app.session?.close()
    }

    func testAFileThatIsNoSongList() async throws {
        let app = await opened()
        let file = URL.temporaryDirectory.appending(path: "\(UUID().uuidString).db")
        try Data("no songs".utf8).write(to: file)
        defer { try? FileManager.default.removeItem(at: file) }
        let problem = await app.importSongs(from: file)
        XCTAssertEqual(problem, "That file is not a song list from a karaoke device.")
        let gone = await app.importSongs(from: file.appending(path: "none"))
        XCTAssertNotNil(gone)
        XCTAssertEqual(app.songList?.ready, false)
        await app.session?.close()
    }

    func testAnotherLanguageReadsTheListAgain() async throws {
        let app = await opened()
        await app.ask { try await $0.startDemo() }
        try await until("the demo") { app.songList?.ready == true }
        await app.screens.songs.start(app)
        await app.screens.songs.list.settled()
        XCTAssertEqual(app.screens.songs.list.answer?.countText, "24 songs")
        await app.ask { try await $0.setLanguage(tag: "pt-BR") }
        try await until("the words") { app.words("Songs") == "Músicas" }
        try await until("the list") { app.screens.songs.list.answer?.countText == "24 músicas" }
        await app.session?.close()
    }

    func testThePlaceIsKeptOverARestart() async throws {
        let file = try await songListFile()
        defer { try? FileManager.default.removeItem(at: file) }
        var app = await opened()
        let problem = await app.importSongs(from: file)
        XCTAssertNil(problem)
        try await until("the songs") { app.songList?.ready == true }
        var songs = app.screens.songs
        await songs.start(app)
        XCTAssertNotEqual(songs.list.request.languageID, 0, "a new list begins in one language")
        songs.narrow(songs.list) { $0.languageID = 0 }
        app.screen = .artists
        songs.show(.artists)
        await songs.list.settled()
        let artist = try XCTUnwrap(songs.list.artists.last)
        songs.path = [OpenedArtist(id: artist.id, name: artist.name)]
        await songs.opened?.settled()
        XCTAssertEqual(songs.opened?.count, artist.songs)
        await app.screens.songs.keepPlace(app)
        await app.session?.close()

        app = await opened()
        songs = app.screens.songs
        await songs.start(app)
        XCTAssertEqual(app.screen, .artists)
        XCTAssertEqual(songs.path.map(\.id), [artist.id])
        await songs.opened?.settled()
        XCTAssertEqual(songs.opened?.answer?.artist.name, artist.name)
        // The language that is chosen in an artist goes on in the list.
        let opened = try XCTUnwrap(songs.opened)
        songs.narrow(opened) { $0.languageID = 1 }
        songs.path = []
        XCTAssertEqual(songs.list.request.languageID, 1)
        XCTAssertEqual(songs.list.request.artistID, 0)
        await app.session?.close()
    }
}
