import XCTest

@testable import CKKaraoke

@MainActor
final class PressTests: XCTestCase {
    private func wait(until isTrue: () -> Bool, line: UInt = #line) async throws {
        for _ in 0..<200 where !isTrue() { try await Task.sleep(for: .milliseconds(10)) }
        XCTAssertTrue(isTrue(), line: line)
    }

    func testAPressShowsThatItWorksAndThenItsAnswer() async throws {
        let press = Press(patience: .milliseconds(10), stay: .milliseconds(50))
        let (answers, answer) = AsyncStream.makeStream(of: Bool.self)
        let task = press.run {
            for await isDone in answers { return isDone }
            return false
        }
        XCTAssertEqual(press.phase, .idle)
        try await wait { press.phase == .working }
        answer.yield(true)
        try await wait { press.phase == .done }
        await task?.value
        XCTAssertEqual(press.phase, .idle)
    }

    func testAQuickAnswerNeverShowsWork() async throws {
        let press = Press(patience: .seconds(60), stay: .milliseconds(50))
        press.run { false }
        try await wait { press.phase != .idle }
        XCTAssertEqual(press.phase, .failed)
    }

    func testASecondPressWaitsForTheAnswerOfTheFirst() async throws {
        let press = Press(patience: .milliseconds(1), stay: .seconds(60))
        let (answers, answer) = AsyncStream.makeStream(of: Bool.self)
        press.run {
            for await isDone in answers { return isDone }
            return false
        }
        XCTAssertNil(press.run { true })
        answer.yield(false)
        try await wait { press.phase == .failed }
        // While the first answer is still shown.
        XCTAssertNotNil(press.run { true })
        try await wait { press.phase == .done }
    }

    func testTheNewestNoticeTakesTheWholeTime() async throws {
        let notices = Notices(stay: .milliseconds(400))
        notices.say(Notice(text: "Queued: Harbor"))
        try await Task.sleep(for: .milliseconds(250))
        notices.say(Notice(text: "Queued: Kite Season"))
        try await Task.sleep(for: .milliseconds(250))
        XCTAssertEqual(notices.current?.text, "Queued: Kite Season")
        try await wait { notices.current == nil }
    }
}
