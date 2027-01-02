import XCTest

/// Measures how the long list scrolls. **Run it on a device, in a Release build**: the scheme `Scrolling` does the
/// second. The simulator runs on the Mac's processor and proves nothing.
///
/// The result has the frame rate and the hitches, which are the frames that came too late.
@MainActor
final class ScrollingTests: XCTestCase {
    /// All songs at once, from the first one.
    func testFromTheTop() { measureSwipes([]) }

    /// Far down, where a fault shows that grows with the number of rows above.
    func testFarDown() { measureSwipes(["-long-list-row", "9000"]) }

    /// The songs come fifty at a time, as from a core that reads on.
    func testWithPages() { measureSwipes(["-long-list-page", "50"]) }

    /// The same rows, which the Go core reads from a song list fifty at a time. `scrolling.sh` says which list.
    func testFromTheCore() {
        measureSwipes(opening: ["-core-songs", ProcessInfo.processInfo.environment["CK_SONGS"] ?? "demo"])
    }

    /// The song screen of the app, over the same list.
    func testTheSongScreen() {
        measureSwipes(
            opening: ["-songs", ProcessInfo.processInfo.environment["CK_SONGS"] ?? "demo"], list: "song-list")
    }

    private func measureSwipes(_ arguments: [String]) {
        measureSwipes(opening: ["-long-list", "11000"] + arguments)
    }

    private func measureSwipes(opening arguments: [String], list name: String = "long-list") {
        let app = XCUIApplication()
        app.launchArguments = arguments
        app.launch()
        let list = app.collectionViews[name]
        XCTAssertTrue(list.waitForExistence(timeout: 60))
        // The place that the list opens at.
        XCTAssertTrue(list.cells.firstMatch.waitForExistence(timeout: 60))

        let options = XCTMeasureOptions()
        // Three rounds did not show a fault that grows with the number of rows.
        options.iterationCount = 7
        measure(metrics: [XCTOSSignpostMetric.scrollingAndDecelerationMetric], options: options) {
            for _ in 0..<3 { list.swipeUp(velocity: .fast) }
        }
    }
}
