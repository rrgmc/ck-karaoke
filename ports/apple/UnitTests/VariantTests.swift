import XCTest

@testable import CKKaraoke

final class VariantTests: XCTestCase {
    func testThisIsCKKaraoke() {
        XCTAssertEqual(AppVariant.current, .karaoke)
    }

    /// The web-based app has its data there, and an update must find it.
    func testTheDataFolderIsTheOneOfTheWebBasedApp() {
        #if os(macOS)
        XCTAssertEqual(DataFolder.name(forApp: "com.rrgmc.ckkaraoke"), "CK Karaoke")
        XCTAssertEqual(DataFolder.name(forApp: "com.rrgmc.ckqueueremote"), "CK Queue Remote")
        // A trial app never opens somebody's favorites.
        XCTAssertEqual(DataFolder.name(forApp: "com.rrgmc.ckkaraoke.native"), "com.rrgmc.ckkaraoke.native")
        #else
        XCTAssertEqual(DataFolder.name(forApp: "com.rrgmc.ckkaraoke"), "ckkaraoke")
        XCTAssertEqual(DataFolder.standard.lastPathComponent, "ckkaraoke")
        #endif
    }

    @MainActor func testALevelAndItsRow() {
        let mixer = PlayerCard.Mixer(key: 0, tempo: 0, song: 91, mic: 66, echo: nil)
        XCTAssertEqual(PlayerAction.Level.allCases.map(mixer.level), [91, 66, nil])
    }
}
