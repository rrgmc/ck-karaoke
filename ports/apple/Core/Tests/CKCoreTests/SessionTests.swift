import CKCore
import Foundation
import XCTest

/// The whole way from Swift through the library and back, in the demo. No test searches the network: an address of
/// this computer where nothing answers takes the place of the search.
final class SessionTests: XCTestCase {
    private var folder = URL.temporaryDirectory

    override func setUp() async throws { folder = URL.temporaryDirectory.appending(path: UUID().uuidString) }
    override func tearDown() async throws { try? FileManager.default.removeItem(at: folder) }

    private func open(languages: [String] = ["en"]) async throws -> Session {
        var options = await SessionOptions.thisDevice(backend: .unit, folder: folder, address: "127.0.0.1:9")
        options.languages = languages
        return try await Session.open(options)
    }

    /// Reads updates until one satisfies `isWanted`. Updates of different kinds come in no fixed order.
    private func wait(_ session: Session, for isWanted: @escaping @Sendable (Update) -> Bool) async throws {
        try await withThrowingTaskGroup(of: Bool.self) { group in
            group.addTask {
                for await update in session.updates where isWanted(update) { return true }
                return false
            }
            group.addTask {
                try await Task.sleep(for: .seconds(20))
                return false
            }
            let arrived = try await group.next() ?? false
            group.cancelAll()
            XCTAssertTrue(arrived, "the update did not come")
        }
    }

    func testASongIsQueuedInTheDemo() async throws {
        let session = try await open()
        try await session.startDemo()
        try await wait(session) { if case .connection(let now) = $0 { now.online } else { false } }

        let first = try await session.browse(request: BrowseRequest(mode: .songs, limit: 5))
        XCTAssertEqual(first.songs.count, 5)
        XCTAssertTrue(first.folders.isEmpty, "a list that Go never made is empty")
        let next = try await session.browse(request: BrowseRequest(mode: .songs, offset: first.nextOffset, limit: 5))
        XCTAssertNotEqual(next.songs.first, first.songs.first)

        let id = "\(first.songs[0].id)"
        let done = try await session.songAction(action: .reserve, songID: id)
        XCTAssertFalse(done.said.text.isEmpty)
        try await wait(session) {
            if case .queue(let queue) = $0 { queue.entries.contains { $0.songID == id } } else { false }
        }
        await session.close()
    }

    func testAnErrorHasACodeAndASentence() async throws {
        let session = try await open(languages: ["pt-BR"])
        do {
            _ = try await session.browse(request: BrowseRequest(mode: .songs))
            XCTFail("there is no song list yet")
        } catch {
            XCTAssertEqual(error.code, .noSongList)
            XCTAssertFalse(error.said.isEmpty)
        }
        XCTAssertEqual(session.words().language, "pt-BR")
        await session.close()
    }

    func testClosing() async throws {
        let session = try await open()
        let loop = Task { for await _ in session.updates {} }
        await session.close()
        await loop.value
        await session.close()
        session.suspend()
        XCTAssertEqual(session.words(), WordTable())
        do {
            _ = try await session.queue()
            XCTFail("the session is closed")
        } catch {
            XCTAssertEqual(error.code, .closed)
        }
    }

    /// A loop that is canceled ends at once, and the next one is not ended with it.
    func testALoopCanBeCanceled() async throws {
        let session = try await open()
        for _ in 0..<20 {
            let loop = Task { for await _ in session.updates {} }
            await Task.yield()
            loop.cancel()
            await loop.value
        }
        try await wait(session) { if case .app = $0 { true } else { false } }
        await session.close()
    }

    /// More calls at once than the processor has cores, while the app's own tasks go on.
    func testManyCallsAtOnce() async throws {
        let session = try await open()
        try await session.startDemo()
        try await withThrowingTaskGroup(of: Int.self) { group in
            for _ in 0..<100 {
                group.addTask { try await session.browse(request: BrowseRequest(mode: .songs)).songs.count }
            }
            for try await count in group { XCTAssertGreaterThan(count, 0) }
        }
        await session.close()
    }

    func testWordsWithoutASession() {
        let words = Session.wordsFor(languages: ["pt-PT"])
        XCTAssertEqual(words.language, "pt-BR")
        XCTAssertFalse(words.words.isEmpty)
    }

    func testAValueFromANewerCoreIsKept() throws {
        XCTAssertEqual(Code(rawValue: "brand-new"), .unknown("brand-new"))
        XCTAssertEqual(Code.unknown("brand-new").rawValue, "brand-new")
        let text = try JSONEncoder().encode([SongAction.reserveTop])
        XCTAssertEqual(String(decoding: text, as: UTF8.self), #"["reserve-top"]"#)
        XCTAssertEqual(try JSONDecoder().decode([SongAction].self, from: text), [.reserveTop])
    }
}
