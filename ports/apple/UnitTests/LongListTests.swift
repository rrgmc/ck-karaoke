#if os(iOS)
import SwiftUI
import XCTest

@testable import CKKaraoke

/// The long list in a window, where SwiftUI lays it out. `InventedSongs` has titles of one line and of more, so that
/// a height that is guessed is wrong.
@MainActor
final class LongListTests: XCTestCase {
    private var window: UIWindow?

    override func tearDown() async throws {
        window?.isHidden = true
        window?.rootViewController = nil
        window = nil
    }

    /// Opens the list at a row, and returns once nothing moves any more.
    private func open(
        at row: Int?, of songs: Int = 11_000, page: Int? = nil, size: CGSize = CGSize(width: 402, height: 874),
        text: DynamicTypeSize = .large
    ) async throws -> LongListModel {
        window?.isHidden = true
        // A simulator that was just started runs the first test before the app has its scene.
        for _ in 0..<100 where UIApplication.shared.connectedScenes.isEmpty {
            try await Task.sleep(for: .milliseconds(100))
        }
        let scene = try XCTUnwrap(UIApplication.shared.connectedScenes.first as? UIWindowScene)
        let model = LongListModel(songs: songs, page: page, row: row)
        let window = UIWindow(windowScene: scene)
        window.frame = CGRect(origin: .zero, size: size)
        window.rootViewController = UIHostingController(
            rootView: LongListScreen(model: model, start: row).dynamicTypeSize(text))
        window.makeKeyAndVisible()
        self.window = window
        let end = ContinuousClock.now + .seconds(20)
        while foundList == nil, .now < end { try await Task.sleep(for: .milliseconds(100)) }
        try await Task.sleep(for: .seconds(1))
        return model
    }

    func testTheListOpensAtItsRow() async throws {
        for text in [DynamicTypeSize.large, .accessibility5] {
            for row in [3, 71, 9_000] {
                try await assertAtTheTop(row, open(at: row, text: text))
            }
        }
    }

    func testTheListOpensAtItsRowWithPages() async throws {
        let model = try await open(at: 139, page: 50)
        try await assertAtTheTop(139, model)
        XCTAssertGreaterThanOrEqual(model.count, 189)
        model.more()
        try await Task.sleep(for: .milliseconds(300))
        try await assertAtTheTop(139, model)
    }

    func testANewListStandsAtItsTop() async throws {
        let model = try await open(at: nil)
        XCTAssertEqual(model.scroll.top, ListScroll.header)
    }

    /// The top joins the list on a phone that is turned, and leaves it again.
    func testAPhoneThatIsTurnedKeepsItsRow() async throws {
        let model = try await open(at: 68)
        for size in [CGSize(width: 874, height: 402), CGSize(width: 402, height: 874)] {
            window?.frame = CGRect(origin: .zero, size: size)
            try await Task.sleep(for: .seconds(1))
            try await assertAtTheTop(68, model)
        }
    }

    /// Without room even for the top, the screen must settle too. A layout that changes back and forth never
    /// returns.
    func testAWindowWithNoHeightSettles() async throws {
        let model = try await open(at: nil, of: 20)
        for height in [0, 1, 120, 874] {
            window?.frame.size.height = CGFloat(height)
            window?.layoutIfNeeded()
            try await Task.sleep(for: .milliseconds(200))
        }
        XCTAssertEqual(model.scroll.top, ListScroll.header)
    }

    /// The badge has the height of the buttons, so the list does not move under a finger.
    func testNoRowChangesItsHeightWithAnAnswer() async throws {
        let model = try await open(at: nil)
        let view = try systemList()
        let before = view.cellForItem(at: IndexPath(item: 2, section: 0))?.frame
        model.queue(1)
        try await Task.sleep(for: .milliseconds(900))
        XCTAssertEqual(model.states[1], .answered(.init(text: "queued")))
        XCTAssertNotNil(before)
        XCTAssertEqual(view.cellForItem(at: IndexPath(item: 2, section: 0))?.frame, before)
    }

    // MARK: The system's list

    private var foundList: UICollectionView? {
        func find(_ view: UIView) -> UICollectionView? {
            if let list = view as? UICollectionView { return list }
            for child in view.subviews {
                if let list = find(child) { return list }
            }
            return nil
        }
        return window.flatMap(find)
    }

    private func systemList() throws -> UICollectionView { try XCTUnwrap(foundList) }

    /// The row stands right under the bars, to the point. The system can correct the heights above it for a moment,
    /// so this waits for up to three seconds.
    private func assertAtTheTop(_ row: Int, _ model: LongListModel, line: UInt = #line) async throws {
        let view = try systemList()
        for _ in 0..<30 {
            let place = view.layoutAttributesForItem(at: IndexPath(item: row + 1, section: 0))?.frame.minY
            if let place, abs(place - view.contentOffset.y - view.adjustedContentInset.top) < 1 { break }
            try await Task.sleep(for: .milliseconds(100))
        }
        XCTAssertEqual(model.scroll.top, row, line: line)
        let place = try XCTUnwrap(view.layoutAttributesForItem(at: IndexPath(item: row + 1, section: 0)))
        XCTAssertEqual(
            place.frame.minY, view.contentOffset.y + view.adjustedContentInset.top, accuracy: 1, line: line)
        XCTAssertNotNil(view.cellForItem(at: IndexPath(item: row + 1, section: 0)), "it is drawn", line: line)
    }
}
#endif
