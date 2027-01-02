import Network
import XCTest

/// Uses the song buttons, *Now* and *Queue* as a person does, in the demo. The tests of the connection talk to the
/// karaoke unit of the tests, `internal/cmd/fakeunit`, which `test.sh` starts on this computer.
///
/// **Nothing here searches the network**: `launch` always gives the app an address.
@MainActor
final class ControlScreenTests: XCTestCase {
    private var app = XCUIApplication()
    private var words = Words.english

    override func setUp() async throws {
        continueAfterFailure = false
        // `TEST_RUNNER_CK_LANDSCAPE=1` before `xcodebuild` runs everything on a device on its side.
        let isOnItsSide = ProcessInfo.processInfo.environment["CK_LANDSCAPE"] != nil
        XCUIDevice.shared.orientation = isOnItsSide ? .landscapeLeft : .portrait
    }

    /// What a test looks for, in the two languages of the app.
    private struct Words {
        let demo, now, queue, songs, add, next, play, up, remove, cancel: String
        static let english = Words(
            demo: "Try the demo", now: "Now", queue: "Queue", songs: "Songs", add: "Add to queue", next: "Play next",
            play: "Play now", up: "Move up", remove: "Remove from queue", cancel: "Cancel")
        static let portuguese = Words(
            demo: "Experimentar a demonstração", now: "Tocando", queue: "Fila", songs: "Músicas",
            add: "Adicionar à fila", next: "Tocar em seguida", play: "Tocar agora", up: "Subir",
            remove: "Tirar da fila", cancel: "Cancelar")
    }

    private func launch(address: String = "127.0.0.1:9", language: String = "en", _ arguments: [String] = []) {
        app.terminate()
        app = XCUIApplication()
        app.launchArguments =
            ["-address", address, "-folder", UUID().uuidString, "-AppleLanguages", "(\(language))"] + arguments
        app.launch()
    }

    private func launchTheDemo(language: String = "en", _ arguments: [String] = []) {
        words = language == "en" ? .english : .portuguese
        launch(language: language, arguments)
        let demo = app.buttons[words.demo]
        XCTAssertTrue(demo.waitForExistence(timeout: 20))
        for _ in 0..<5 where !demo.isHittable { app.swipeUp() }
        demo.tap()
        XCTAssertTrue(songs.cells.buttons[words.add].firstMatch.waitForExistence(timeout: 20))
    }

    private var songs: XCUIElement { app.collectionViews["song-list"].firstMatch }
    private var queue: XCUIElement { app.collectionViews["queue-list"].firstMatch }
    /// The songs of the queue, without the count over them.
    private var waiting: XCUIElementQuery {
        queue.cells.containing(NSPredicate(format: "label BEGINSWITH %@", words.remove + ", "))
    }

    /// The ⋯ over the list.
    private var extras: XCUIElement { app.descendants(matching: .any)["extra-switch"].firstMatch }

    private func open(_ screen: String, title: String) {
        let entry = app.descendants(matching: .any)["sidebar-\(screen)"].firstMatch
        if entry.exists { return entry.tap() }
        // An iPad with large text has its tabs on top, which are no tab bar to a test.
        let bar = app.tabBars.firstMatch
        let tabs = bar.exists ? bar.buttons : app.buttons
        tabs.matching(NSPredicate(format: "label BEGINSWITH %@", title)).firstMatch.tap()
    }

    private func see(_ text: String, _ timeout: TimeInterval = 10, line: UInt = #line) {
        let element = app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", text)).firstMatch
        XCTAssertTrue(element.waitForExistence(timeout: timeout), "“\(text)” is not on the screen", line: line)
    }

    private func until(_ what: String, _ timeout: TimeInterval = 10, line: UInt = #line, _ holds: () -> Bool) {
        let end = Date(timeIntervalSinceNow: timeout)
        while !holds() {
            guard Date() < end else { return XCTFail(what, line: line) }
            usleep(200_000)
        }
    }

    private func keep(_ name: String) {
        let picture = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        picture.name = name
        picture.lifetime = .keepAlways
        add(picture)
    }

    /// The song of a row: its first text has the title, the artist and the number.
    private func name(_ row: XCUIElement) -> String { row.staticTexts.firstMatch.label }

    // MARK: The demo

    func testASongFromTheListThroughTheQueue() {
        launchTheDemo()
        let row = songs.cells.containing(.button, identifier: words.add).element(boundBy: 2)
        XCTAssertFalse(app.buttons[words.play].exists, "nobody goes before the others by a slip")
        row.buttons[words.add].tap()
        see("queued")
        extras.tap()
        XCTAssertTrue(songs.buttons[words.play].firstMatch.waitForExistence(timeout: 5))
        XCTAssertFalse(app.buttons["Find it on YouTube"].exists, "nobody recorded the songs of the demo")
        songs.cells.containing(.button, identifier: words.next).element(boundBy: 3).buttons[words.next].tap()
        see("next up")

        open("queue", title: words.queue)
        see("4 reserved")
        XCTAssertEqual(waiting.count, 4)
        let last = name(waiting.element(boundBy: 3))
        XCTAssertFalse(waiting.element(boundBy: 0).buttons.matching(byTitle: words.up).firstMatch.isEnabled)
        waiting.element(boundBy: 3).buttons.matching(byTitle: words.up).firstMatch.tap()
        until("the song moved up") { name(waiting.element(boundBy: 2)).dropFirst(3) == last.dropFirst(3) }

        waiting.element(boundBy: 2).buttons.matching(byTitle: words.remove).firstMatch.tap()
        XCTAssertTrue(app.alerts.firstMatch.waitForExistence(timeout: 5))
        keep("queue-remove")
        app.alerts.buttons[words.cancel].tap()
        XCTAssertEqual(waiting.count, 4)
        waiting.element(boundBy: 2).buttons.matching(byTitle: words.remove).firstMatch.tap()
        app.alerts.buttons[words.remove].tap()
        until("the song is gone") { waiting.count == 3 }
        see("3 reserved")
        for left in [2, 1, 0] {
            waiting.element(boundBy: 0).swipeLeft(velocity: .slow)
            app.buttons.matching(byTitle: words.remove).allElementsBoundByIndex.first { $0.label == words.remove }?.tap()
            XCTAssertTrue(app.alerts.firstMatch.waitForExistence(timeout: 5))
            app.alerts.buttons[words.remove].tap()
            until("\(left) songs") { waiting.count == left }
        }
        see("The queue is empty.")
        keep("queue-empty")
    }

    func testThePlayer() {
        launchTheDemo()
        open("now", title: words.now)
        /// Whether the value between the two buttons of a control holds.
        func shows(_ control: String, _ condition: String, _ value: String) -> Bool {
            app.descendants(matching: .any)
                .matching(NSPredicate(format: "label == %@ AND value \(condition) %@", control, value)).firstMatch.exists
        }
        XCTAssertTrue(app.scrollViews["player"].waitForExistence(timeout: 10))
        func press(_ button: String) {
            let button = app.buttons[button]
            for _ in 0..<4 where !button.isHittable { app.scrollViews["player"].swipeUp() }
            button.tap()
        }
        press("Key +")
        until("the key") { shows("Key", "==", "+1") }
        press("Key, reset")
        until("the key") { shows("Key", "==", "0") }
        // The demo begins in the middle.
        XCTAssertTrue(shows("Song", "==", "50"))
        press("Song +")
        until("the volume") { shows("Song", "BEGINSWITH", "5") && !shows("Song", "==", "50") }
        press("Toggle")
        for _ in 0..<3 { app.scrollViews["player"].swipeDown() }
        press("Skip")
        press("Skip")
        press("Skip")
        see("Nothing playing")
        keep("now-nothing")
    }

    /// Without a machine, every control stays in its place and does nothing.
    func testNoMachine() {
        launch(["-songs", "demo"])
        let button = songs.cells.buttons[words.add].firstMatch
        XCTAssertTrue(button.waitForExistence(timeout: 20))
        XCTAssertFalse(button.isEnabled)
        XCTAssertTrue(songs.buttons["Find it on YouTube"].firstMatch.isEnabled)
        keep("away-songs")
        open("now", title: words.now)
        XCTAssertTrue(app.buttons["Pause"].waitForExistence(timeout: 10))
        XCTAssertFalse(app.buttons["Pause"].isEnabled)
        keep("away-now")
        open("queue", title: words.queue)
        see("Device unreachable")
        keep("away-queue")
    }

    /// Each screen in the looks that it is checked in.
    func testPictures() {
        let looks = [
            ("light", "en", []), ("dark", "pt-BR", ["-dark", "YES"]), ("largest", "pt-BR", ["-largest-text", "YES"]),
        ]
        for (look, language, arguments) in looks {
            launchTheDemo(language: language, arguments)
            keep("songs-\(look)")
            extras.tap()
            XCTAssertTrue(songs.buttons[words.next].firstMatch.waitForExistence(timeout: 5))
            for _ in 0..<3 where !songs.buttons[words.next].firstMatch.isHittable { songs.swipeUp(velocity: .slow) }
            songs.buttons[words.next].firstMatch.tap()
            usleep(600_000)
            keep("songs-all-buttons-\(look)")
            open("now", title: words.now)
            XCTAssertTrue(app.scrollViews["player"].waitForExistence(timeout: 5))
            sleep(1)
            keep("now-\(look)")
            app.scrollViews["player"].swipeUp()
            sleep(1)
            keep("now-mixer-\(look)")
            open("queue", title: words.queue)
            XCTAssertTrue(waiting.firstMatch.waitForExistence(timeout: 5))
            keep("queue-\(look)")
        }
    }

    // MARK: The connection

    /// How many connections the unit has now, and how many it ever had.
    private struct Connections: Equatable { var open = -1, ever = -1 }

    private func unit() throws -> String {
        guard let unit = ProcessInfo.processInfo.environment["CK_FAKE_UNIT"] else {
            throw XCTSkip("no unit: test.sh --all starts one")
        }
        return unit
    }

    /// The unit tells it over TCP, in one line.
    private func connections(_ unit: String) -> Connections {
        let parts = unit.split(separator: ":")
        let socket = NWConnection(host: .init(String(parts[0])), port: .init(String(parts[1]))!, using: .tcp)
        let answered = expectation(description: "the unit answers")
        nonisolated(unsafe) var told = Connections()
        socket.receive(minimumIncompleteLength: 1, maximumLength: 100) { data, _, _, _ in
            let numbers = String(decoding: data ?? Data(), as: UTF8.self).split { !$0.isNumber }.compactMap { Int($0) }
            if numbers.count == 2 { told = Connections(open: numbers[0], ever: numbers[1]) }
            answered.fulfill()
        }
        socket.start(queue: .global())
        wait(for: [answered], timeout: 5)
        socket.cancel()
        return told
    }

    func testTheConnectionClosesInTheBackgroundAndComesBack() throws {
        let unit = try unit()
        until("no connection of another test", 20) { connections(unit).open == 0 }
        let ever = connections(unit).ever
        launch(address: unit, ["-songs", "demo"])
        XCTAssertTrue(songs.cells.buttons[words.add].firstMatch.waitForExistence(timeout: 20))
        until("the app is connected") { connections(unit) == Connections(open: 1, ever: ever + 1) }
        until("the song can be queued") { songs.cells.buttons[words.add].firstMatch.isEnabled }
        songs.cells.buttons[words.add].firstMatch.tap()
        see("queued")

        // A look at another app.
        XCUIDevice.shared.press(.home)
        sleep(10)
        XCTAssertEqual(connections(unit), Connections(open: 1, ever: ever + 1), "it is held")
        app.activate()
        open("now", title: words.now)
        see("FAKE SONG")
        XCTAssertEqual(connections(unit).ever, ever + 1, "and was never closed")

        XCUIDevice.shared.press(.home)
        let left = Date()
        until("the connection is closed", 45) { connections(unit).open == 0 }
        let held = Date().timeIntervalSince(left)
        XCTContext.runActivity(named: "held for \(held) seconds") { _ in }
        XCTAssertGreaterThan(held, 15)
        XCTAssertLessThan(held, 30)
        sleep(15)
        XCTAssertEqual(connections(unit).open, 0, "a closed connection stays closed")
        app.activate()
        until("it is there again") { connections(unit) == Connections(open: 1, ever: ever + 2) }
        XCTAssertTrue(app.buttons["Pause"].isEnabled)
        keep("now-after-the-background")
    }

    /// A person who ends the app in the app switcher gives the place on the unit back. A connection that only breaks
    /// stays open there for longer than this waits.
    func testEndingTheAppClosesTheConnection() throws {
        let unit = try unit()
        try XCTSkipIf(UIDevice.current.userInterfaceIdiom == .pad, "its app switcher is another one")
        until("no connection of another test", 20) { connections(unit).open == 0 }
        launch(address: unit, ["-songs", "demo"])
        until("the app is connected", 20) { connections(unit).open == 1 }
        XCUIDevice.shared.press(.home)
        sleep(3)
        let screen = XCUIApplication(bundleIdentifier: "com.apple.springboard")
        func at(_ y: Double) -> XCUICoordinate { screen.coordinate(withNormalizedOffset: .init(dx: 0.5, dy: y)) }
        at(0.999).press(forDuration: 0.1, thenDragTo: at(0.6), withVelocity: .slow, thenHoldForDuration: 1)
        sleep(1)
        keep("app-switcher")
        XCTAssertEqual(connections(unit).open, 1, "it is held until now")
        at(0.5).press(forDuration: 0.05, thenDragTo: at(0.02), withVelocity: .fast, thenHoldForDuration: 0)
        until("the connection is closed", 4) { connections(unit).open == 0 }
        XCTAssertEqual(app.state, .notRunning)
    }
}

extension XCUIElementQuery {
    /// A button of a queue row, which says its song after its title.
    fileprivate func matching(byTitle title: String) -> XCUIElementQuery {
        matching(NSPredicate(format: "label == %@ OR label BEGINSWITH %@", title, title + ", "))
    }
}
