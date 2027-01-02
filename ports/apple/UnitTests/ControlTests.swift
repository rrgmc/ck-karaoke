import CKCore
import XCTest

@testable import CKKaraoke

/// What a press on a song, on the queue and on the player does: over answers that a test gives, and over a real
/// session in the demo.
@MainActor
final class ControlTests: XCTestCase {
    private func until(_ what: String, line: UInt = #line, _ holds: () -> Bool) async throws {
        for _ in 0..<2000 where !holds() { try await Task.sleep(for: .milliseconds(10)) }
        XCTAssertTrue(holds(), what, line: line)
    }

    /// An answer that the test gives when it wants to.
    @MainActor private final class Later<Value: Sendable> {
        private let (answers, source) = AsyncStream.makeStream(of: Value.self)
        func give(_ value: Value) { source.yield(value) }
        func wait() async -> Value {
            for await value in answers { return value }
            fatalError("the test ended")
        }
    }

    // MARK: A row

    private let queued = RowBadge.Answer(text: "queued")

    func testTheAnswerTakesThePlaceOfTheButtonsForAMoment() async throws {
        let presses = RowPresses<Int>(patience: .milliseconds(10), stay: .milliseconds(50))
        let answer = Later<RowBadge.Answer?>()
        let press = presses.run("reserve", on: 12) { await answer.wait() }
        XCTAssertEqual(presses.state(of: 12), .idle)
        try await until("it works") { presses.state(of: 12) == .working("reserve") }
        XCTAssertEqual(presses.working, 12)
        XCTAssertEqual(presses.state(of: 7), .idle)
        XCTAssertNil(presses.run("play", on: 12) { nil }, "one at a time")
        answer.give(queued)
        try await until("the answer") { presses.state(of: 12) == .answered(self.queued) }
        await press?.value
        XCTAssertEqual(presses.state(of: 12), .idle)
    }

    func testAQuickAnswerShowsNoWorkAndNoAnswerBringsTheButtonsBack() async {
        let presses = RowPresses<Int>(patience: .seconds(60), stay: .milliseconds(50))
        await presses.run("reserve", on: 12) { nil }?.value
        XCTAssertEqual(presses.state(of: 12), .idle)
    }

    func testAnOlderAnswerDoesNotClearANewerOne() async throws {
        let presses = RowPresses<Int>(stay: .milliseconds(300))
        let first = presses.run("reserve", on: 12) { self.queued }
        try await until("the answer") { presses.state(of: 12) != .idle }
        try await Task.sleep(for: .milliseconds(150))
        let second = RowBadge.Answer(text: "playing", level: .now)
        presses.run("play", on: 12) { second }
        await first?.value
        XCTAssertEqual(presses.state(of: 12), .answered(second))
    }

    func testWhatTheAnswerLooksLike() {
        func level(_ action: SongAction, _ isKnown: Bool = true) -> RowBadge.Answer.Level {
            RowBadge.Answer(SongDone(action: action.rawValue, acknowledged: isKnown, label: "x")).level
        }
        XCTAssertEqual(level(.reserve), .good)
        XCTAssertEqual(level(.play), .now)
        XCTAssertEqual(level(.reserveTop), .now)
        XCTAssertEqual(level(.play, false), .plain)
    }

    // MARK: The queue

    private func queue(_ ids: String...) -> QueueList {
        QueueList(
            entries: ids.enumerated().map { QueuedSong(position: $0 + 1, entryID: $1, songID: $1) }, total: ids.count)
    }

    private func ids(_ control: ControlModel) -> String { control.queue.entries.map(\.entryID).joined() }

    private func control(settling: Duration = .seconds(60)) -> ControlModel {
        let control = ControlModel(settling: settling)
        control.queue = queue("a", "b", "c")
        return control
    }

    func testAMoveShowsNothingOfTheStepsOfTheUnit() async throws {
        let control = control()
        let answer = Later<Bool>()
        let move = control.change(.up, control.queue.entries[2], removed: "") { await answer.wait() }
        XCTAssertNil(control.change(.remove, control.queue.entries[0], removed: "") { true }, "one change at a time")
        await Task.yield()
        // The unit takes two songs out.
        control.queue = queue("a")
        XCTAssertEqual(ids(control), "abc")
        answer.give(true)
        await move?.value
        XCTAssertEqual(ids(control), "acb")
        XCTAssertEqual(control.queue.entries.map(\.position), [1, 2, 3])
        // It adds them back one by one, and somebody else adds a song.
        control.queue = queue("a", "b")
        XCTAssertEqual(ids(control), "acb")
        control.queue = queue("a", "c", "b", "d")
        XCTAssertEqual(ids(control), "acbd")
        // Nothing stands still any more.
        control.queue = queue("d")
        XCTAssertEqual(ids(control), "d")
    }

    func testAPressThatDidNotBeginLeavesTheQueueFree() async {
        let control = control()
        let entry = control.queue.entries[1]
        let answer = Later<Bool>()
        let before = control.entries.run("up", on: entry.entryID) { _ = await answer.wait(); return nil }
        XCTAssertNil(control.change(.up, entry, removed: "") { true }, "its row still works")
        answer.give(true)
        await before?.value
        let move = control.change(.up, entry, removed: "") { true }
        XCTAssertNotNil(move)
        await move?.value
        XCTAssertEqual(ids(control), "bac")
    }

    func testAMoveThatFailedShowsWhatTheUnitHas() async {
        let control = control()
        await control.change(.down, control.queue.entries[0], removed: "") {
            control.queue = self.queue("b", "c")
            return false
        }?.value
        XCTAssertEqual(ids(control), "bc")
    }

    func testAMoveThatTheUnitNeverShows() async throws {
        let control = control(settling: .milliseconds(50))
        await control.change(.down, control.queue.entries[0], removed: "") { true }?.value
        XCTAssertEqual(ids(control), "bac")
        control.queue = queue("b", "c")
        XCTAssertEqual(ids(control), "bac")
        try await until("what the unit tells") { self.ids(control) == "bc" }
    }

    func testARemovedSongSaysSoUntilItIsGone() async throws {
        let control = control()
        control.change(.remove, control.queue.entries[1], removed: "removed") { true }
        try await until("the answer") {
            control.entries.state(of: "b") == .answered(.init(text: "removed", level: .plain))
        }
        control.queue = queue("a", "c")
        XCTAssertEqual(ids(control), "ac")
    }

    // MARK: The player

    func testTheMixerOfEachMachine() {
        let control = ControlModel()
        XCTAssertNil(control.mixer?.song, "nothing is known before the machine told it")
        control.now = Now(online: true, key: -2, volume: 91, mic: -1)
        XCTAssertEqual(control.mixer, .init(key: -2, tempo: 0, song: 91, mic: nil, echo: 0))
        control.now = Now(online: true, caps: Capabilities(noMixer: true))
        XCTAssertNil(control.mixer)
    }

    // MARK: With a session

    private func demo() async throws -> AppModel {
        let folder = URL.temporaryDirectory.appending(path: UUID().uuidString)
        addTeardownBlock { try? FileManager.default.removeItem(at: folder) }
        let app = AppModel(languages: ["en"]) {
            var options = SessionOptions.thisDevice(backend: .unit, folder: folder, address: "127.0.0.1:9")
            options.languages = ["en"]
            return try await Session.open(options)
        }
        await app.open()
        await app.ask { try await $0.startDemo() }
        try await until("the demo") { app.app.demo && app.gap == nil && app.control.queue.total == 2 }
        return app
    }

    func testASongGoesThroughTheQueue() async throws {
        let app = try await demo()
        let song = Song(id: 90003)
        app.press(.reserve, on: song)
        try await until("the answer") { app.control.songs.state(of: 90003) == .answered(self.queued) }
        try await until("the queue") { app.control.queue.total == 3 }
        XCTAssertEqual(app.queueCount, 3)
        app.change(.up, app.control.queue.entries[2])
        try await until("the move") { app.control.queue.entries[1].songID == "90003" }
        try await until("the move ended") { app.control.entries.state(of: "90003") == .idle }
        app.change(.remove, app.control.queue.entries[1])
        try await until("the removal") { app.control.queue.total == 2 }
        app.press(.play, on: song)
        try await until("the song") { app.control.now.songID == "90003" }
        XCTAssertTrue(app.app.caps.demo)

        // No machine has this song.
        app.press(.reserve, on: Song(id: 1))
        try await until("the failure") {
            app.control.songs.state(of: 1) == .answered(.init(text: "failed", level: .alert))
        }
        XCTAssertEqual(app.notices.current?.level, .alert)
        await app.session?.close()
    }

    func testEveryControlOfThePlayer() async throws {
        let app = try await demo()
        let before = try XCTUnwrap(app.control.mixer)
        for action in [PlayerAction.key(up: true), .tempo(up: false), .level(.song, up: true), .level(.mic, up: false)] {
            let isDone = await app.press(action)
            XCTAssertTrue(isDone, "\(action)")
        }
        try await until("the mixer") {
            guard let mixer = app.control.mixer, let song = mixer.song, let mic = mixer.mic else { return false }
            return mixer.key == 1 && mixer.tempo == -1 && song > before.song! && mic < before.mic!
                && mixer.echo == before.echo
        }
        for action in [PlayerAction.resetKey, .resetTempo, .level(.echo, up: true), .melody, .pause, .repeat] {
            let isDone = await app.press(action)
            XCTAssertTrue(isDone, "\(action)")
        }
        try await until("the mixer") {
            app.control.mixer?.key == 0 && app.control.mixer?.tempo == 0 && app.control.mixer!.echo! > before.echo!
        }
        let isSkipped = await app.press(.skip)
        XCTAssertTrue(isSkipped)
        try await until("the next song") { app.control.queue.total == 1 }
        _ = await app.press(.stop)
        try await until("the end") { !app.control.now.hasSong }
        await app.session?.close()
    }

    func testTheButtonsOfARow() async throws {
        let app = try await demo()
        let song = Song(id: 90003, title: "Harbor", artist: "Copper Lake")
        func line() -> SongLine {
            SongLine(song: song, list: app.screens.songs.list, app: app, labels: .init(app.words))
        }
        XCTAssertEqual(line().actions.map(\.id), ["reserve"])
        XCTAssertNil(line().link, "nobody recorded the songs of the demo")
        app.session?.showActions(on: true)
        try await until("the choice") { app.preferences.showActions }
        XCTAssertEqual(line().actions.map(\.id), ["reserve", "reserve-top", "play"])
        XCTAssertTrue(line().actions.allSatisfy { $0.unavailable == nil })

        // The same app at a unit that does not answer.
        await app.ask { try await $0.stopDemo() }
        try await until("the unit") { !app.app.demo && app.gap != nil }
        XCTAssertNotNil(line().link)
        XCTAssertTrue(line().actions.allSatisfy { $0.unavailable == "Device offline" })

        // A queue manager keeps the order.
        app.hear(.app(AppState(caps: Capabilities(requests: true, noCutAhead: true))))
        XCTAssertEqual(line().actions.map(\.id), ["request"])
        await app.session?.close()
    }
}
