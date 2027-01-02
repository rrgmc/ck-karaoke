import XCTest

/// Runs the Go core inside the app, in the demo: every step of the check, and then its songs in the long list.
@MainActor
final class CoreCheckTests: XCTestCase {
    func testTheDemoRunsThrough() {
        let app = XCUIApplication()
        app.launchArguments = ["-core-check", "demo"]
        app.launch()
        let list = app.collectionViews["long-list"]
        XCTAssertTrue(list.waitForExistence(timeout: 60), app.staticTexts["core-check"].label)
        let steps = app.staticTexts["core-check"].label
        for step in ["opened", "connected", "song list ready", "first page", "queue", "suspended", "resumed", "closed"] {
            XCTAssertTrue(steps.contains(step), "\(step) is not in:\n\(steps)")
        }
        XCTAssertFalse(steps.contains("FAILED"), steps)
        let picture = XCTAttachment(screenshot: app.screenshot())
        picture.name = "core-check"
        picture.lifetime = .keepAlways
        add(picture)
    }
}
