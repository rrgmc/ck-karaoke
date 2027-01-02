import XCTest

/// Uses the app as a person does, in the demo and with the demo's songs as a list of its own.
///
/// **Nothing here searches the network**: `launch` always gives the app an address of this device where nothing
/// answers.
@MainActor
final class AppTests: XCTestCase {
    /// A folder that no other test has, which a second start finds again.
    private let folder = UUID().uuidString
    private var app = XCUIApplication()

    override func setUp() async throws {
        continueAfterFailure = false
        // `TEST_RUNNER_CK_LANDSCAPE=1` before `xcodebuild` runs everything on a device on its side.
        let isOnItsSide = ProcessInfo.processInfo.environment["CK_LANDSCAPE"] != nil
        XCUIDevice.shared.orientation = isOnItsSide ? .landscapeLeft : .portrait
    }

    private func launch(_ arguments: String...) {
        app.terminate()
        app = XCUIApplication()
        app.launchArguments =
            ["-address", "127.0.0.1:9", "-folder", folder, "-AppleLanguages", "(en)", "-AppleLocale", "en_US"] + arguments
        app.launch()
    }

    private var list: XCUIElement { app.collectionViews["song-list"].firstMatch }
    private var search: XCUIElement { app.searchFields.firstMatch }
    private var hasSidebar: Bool { app.descendants(matching: .any)["sidebar-songs"].exists }

    private func see(_ text: String, line: UInt = #line) {
        let words = app.staticTexts.matching(NSPredicate(format: "label CONTAINS %@", text)).firstMatch
        XCTAssertTrue(words.waitForExistence(timeout: 20), "“\(text)” is not on the screen", line: line)
    }

    private func keep(_ name: String) {
        let picture = XCTAttachment(screenshot: XCUIScreen.main.screenshot())
        picture.name = name
        picture.lifetime = .keepAlways
        add(picture)
    }

    /// Goes to a screen, in the tabs of a phone or the sidebar of a wide window.
    private func open(_ screen: String, title: String) {
        if hasSidebar {
            app.descendants(matching: .any)["sidebar-\(screen)"].firstMatch.tap()
        } else if app.segmentedControls.buttons[title].exists {
            app.segmentedControls.buttons[title].tap()
        } else {
            app.tabBars.buttons[title].firstMatch.tap()
        }
    }

    func testTheFirstStartIntoTheDemoAndBack() {
        launch()
        see("No song list yet")
        see("Device unreachable")
        let address = app.textFields["address"]
        address.tap()
        address.typeText("two words\n")
        see("That is not an address.")
        keep("first-start-wrong-address")
        address.tap()
        address.typeText(String(repeating: XCUIKeyboardKey.delete.rawValue, count: 9) + "127.0.0.1:10\n")
        see("retrying 127.0.0.1:10")
        // A typed address goes before every other. Without it, the one of the launch argument is used again.
        app.buttons["Search the network"].tap()
        see("retrying 127.0.0.1:9")
        XCTAssertFalse(app.buttons["Search the network"].exists)

        let demo = app.buttons["Try the demo"]
        if !demo.isHittable { app.swipeUp() }
        demo.tap()
        see("Demo: a simulated karaoke machine with invented songs")
        see("24 songs")
        keep("songs-demo")
        for (screen, title) in [("now", "Now"), ("queue", "Queue"), ("settings", "Settings"), ("songs", "Songs")] {
            open(screen, title: title)
            XCTAssertTrue(app.navigationBars[title].waitForExistence(timeout: 10), title)
        }
        app.buttons["Leave the demo"].tap()
        see("No song list yet")
    }

    func testASearch() {
        launch("-songs", "demo")
        see("40 songs")
        search.tap()
        search.typeText("coffee")
        see("ANCHORS IN MY COFFEE")
        see("1 song")
        XCTAssertEqual(list.staticTexts.matching(NSPredicate(format: "label CONTAINS '#'")).count, 1)
        keep("songs-search")
        search.typeText("zzz")
        see("Nothing matches “coffeezzz”.")
        keep("songs-nothing-found")
    }

    func testAnArtist() {
        launch("-songs", "demo")
        see("40 songs")
        open("artists", title: "Artists")
        see("10 artists")
        keep("artists")
        list.buttons.matching(NSPredicate(format: "label CONTAINS 'Dona Berinjela'")).firstMatch.tap()
        XCTAssertTrue(app.navigationBars["Dona Berinjela"].waitForExistence(timeout: 10))
        see("4 songs")
        keep("artist")

        // The app opens there again.
        sleep(1)
        launch("-songs", "demo")
        XCTAssertTrue(app.navigationBars["Dona Berinjela"].waitForExistence(timeout: 20))
        app.navigationBars.buttons["Artists"].firstMatch.tap()
        see("10 artists")
    }

    func testThePlaceIsKeptOverARestart() {
        launch("-songs", "demo")
        see("40 songs")
        let atTheTop = firstSong()
        list.swipeUp(velocity: 500)
        // The place is kept when the list stands still.
        sleep(2)
        let before = firstSong()
        XCTAssertNotEqual(before, "none")
        XCTAssertNotEqual(before, atTheTop, "the list moved")
        launch("-songs", "demo")
        XCTAssertTrue(list.waitForExistence(timeout: 20))
        sleep(2)
        XCTAssertEqual(firstSong(), before)

        // It is also there after another screen, and after a look at another app.
        open("queue", title: "Queue")
        open("songs", title: "Songs")
        sleep(1)
        XCTAssertEqual(firstSong(), before)
        XCUIDevice.shared.press(.home)
        app.activate()
        XCTAssertTrue(list.waitForExistence(timeout: 20))
        XCTAssertEqual(firstSong(), before)
    }

    /// The number of the song at the top. Like `ListScroll`, it takes the first row of which at least half is seen.
    private func firstSong() -> String {
        let top = list.frame.minY
        let number = NSPredicate(format: "label CONTAINS '#'")
        let rows = list.cells.containing(number).allElementsBoundByIndex
        // A point more, because a row that is brought to the top may stand a part of a point above it.
        let first = rows.filter { $0.frame.midY + 1 >= top }.min { $0.frame.minY < $1.frame.minY }
        return first?.descendants(matching: .any).matching(number).firstMatch.label ?? "none"
    }

    /// The states that need a machine, or an answer that a test cannot give.
    func testTheStatesOfTheFirstStart() {
        let said = [
            "searching": "Looking for a karaoke device", "denied": "not allowed to use the local network",
            "connected": "Connected to the karaoke device", "downloading": "Downloading the song list",
            "failed": "could not be downloaded",
        ]
        for (stage, text) in said {
            launch("-stage", stage)
            see(text)
            keep("first-start-\(stage)")
        }
        launch("-stage", "closed")
        XCTAssertTrue(app.buttons["Try again"].waitForExistence(timeout: 20))
        keep("not-opened")
    }
}
