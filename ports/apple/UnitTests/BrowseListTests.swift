import CKCore
import XCTest

@testable import CKKaraoke

/// What a list does with its questions and answers. The answers come from the test, in the order that it chooses.
@MainActor
final class BrowseListTests: XCTestCase {
    /// Answers each question when the test says so, or at once.
    @MainActor private final class Reader {
        var questions: [BrowseRequest] = []
        var total = 120
        var failure: SessionError?
        /// The questions that wait for `release`.
        var isHeld = false
        private var held: [CheckedContinuation<Void, Never>] = []

        func read(_ question: BrowseRequest) async throws -> Browse {
            questions.append(question)
            if isHeld { await withCheckedContinuation { held.append($0) } }
            if let failure { throw failure }
            let rows = question.offset..<min(question.offset + question.limit, total)
            return Browse(
                mode: question.mode, text: question.text,
                songs: rows.map { Song(id: $0, title: "\(question.text)\($0)") }, total: total,
                nextOffset: rows.upperBound, hasMore: rows.upperBound < total)
        }

        func release() {
            isHeld = false
            held.forEach { $0.resume() }
            held = []
        }
    }

    private var reader: Reader!
    private var list: BrowseList!

    override func setUp() async throws {
        let reader = Reader()
        self.reader = reader
        list = BrowseList(BrowseRequest(mode: .songs)) { try await reader.read($0) }
    }

    private func until(_ what: String, _ holds: () -> Bool) async throws {
        for _ in 0..<500 where !holds() { try await Task.sleep(for: .milliseconds(10)) }
        XCTAssertTrue(holds(), what)
    }

    func testItReadsOnPageByPage() async throws {
        list.start()
        list.start()
        await list.settled()
        XCTAssertEqual(list.count, 50)
        // Two rows near the end appear at once.
        list.more()
        list.more()
        try await until("the second page") { list.count == 100 }
        try await until("the last page") {
            list.more()
            return list.count == 120
        }
        list.more()
        XCTAssertEqual(reader.questions.map(\.offset), [0, 50, 100])
        XCTAssertEqual(list.songs.map(\.id), Array(0..<120))
    }

    func testTheNewestQuestionWins() async throws {
        reader.isHeld = true
        for text in ["m", "mo", "moo", "moon"] {
            list.narrow { $0.text = text }
            // The first one is out now.
            if text == "m" { try await until("a question") { reader.questions.count == 1 } }
        }
        reader.release()
        await list.settled()
        XCTAssertEqual(reader.questions.map(\.text), ["m", "moon"], "nobody waits for the ones between")
        XCTAssertEqual(list.songs.first?.title, "moon0")
        XCTAssertEqual(list.count, 50)
    }

    func testAPageOfAnOlderQuestionIsDropped() async throws {
        list.start()
        await list.settled()
        reader.isHeld = true
        list.more()
        try await until("the page is asked for") { reader.questions.count == 2 }
        list.narrow { $0.text = "b" }
        reader.release()
        await list.settled()
        try await Task.sleep(for: .milliseconds(50))
        XCTAssertEqual(list.songs.map(\.title), (0..<50).map { "b\($0)" })
    }

    func testItReadsDownToTheRowSomebodyLeft() async {
        list.restore(BrowseRequest(mode: .songs, text: "a"), row: 64)
        XCTAssertEqual(list.row, 64, "before the rows are read")
        await list.settled()
        XCTAssertEqual(reader.questions.map(\.limit), [114])
        XCTAssertEqual(list.goal, 64)
        list.arrived()
        XCTAssertNil(list.goal)
    }

    func testARowThatIsGoneIsNoPlace() async {
        reader.total = 10
        list.restore(BrowseRequest(mode: .songs), row: 64)
        await list.settled()
        XCTAssertNil(list.goal)
        XCTAssertEqual(list.count, 10)
    }

    func testAFailureKeepsTheRowsAndCanBeTriedAgain() async {
        list.start()
        await list.settled()
        reader.failure = SessionError(code: .failed, said: "That did not work.")
        list.readAgain()
        await list.settled()
        XCTAssertEqual(list.failure, "That did not work.")
        XCTAssertEqual(list.count, 50)
        reader.failure = nil
        list.readAgain()
        await list.settled()
        XCTAssertNil(list.failure)
    }
}
