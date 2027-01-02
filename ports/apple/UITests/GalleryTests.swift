import XCTest

/// Opens every page of the gallery and keeps a picture of each, in light and in dark.
///
/// `test.sh --pictures <folder>` copies them out of the result. They are what the system draws, with its bars.
/// `gallery.sh` has the pages in their whole length.
@MainActor
final class GalleryTests: XCTestCase {
    /// `GalleryPage`'s cases. A test of the interface runs beside the app and cannot see its types.
    private static let pages = [
        "buttons", "songs", "queue", "names", "filters", "banners", "player", "bar", "states", "folders", "screen",
    ]

    func testEveryPageOpens() {
        continueAfterFailure = true
        for page in Self.pages {
            for isDark in [false, true] {
                let app = XCUIApplication()
                app.launchArguments = ["-gallery", page, "-dark", isDark ? "YES" : "NO"]
                app.launch()
                let name = "\(page)-\(isDark ? "dark" : "light")"
                XCTAssertTrue(
                    app.descendants(matching: .any)["gallery-\(page)"].firstMatch.waitForExistence(timeout: 20), name)
                let picture = XCTAttachment(screenshot: app.screenshot())
                picture.name = name
                picture.lifetime = .keepAlways
                add(picture)
            }
        }
    }
}
