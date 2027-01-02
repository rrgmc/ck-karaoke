import CKCore
import XCTest

@testable import CKKaraoke

/// When the connection closes as the app leaves the screen. That it does close at the unit is in `UITests`.
@MainActor
final class LeavingTests: XCTestCase {
    /// The time of the system, which the test sets.
    @MainActor private final class Time {
        var left = 30.0
        var hasBegun = 0
        var hasEnded = 0
        var expired: (@MainActor () -> Void)?

        var grace: Leaving.Grace {
            .init(
                begin: { self.expired = $0; self.hasBegun += 1 }, left: { self.left }, end: { self.hasEnded += 1 })
        }
    }

    private let time = Time()

    /// An app in the demo, whose connection to the unit looks for an address where nothing answers.
    private func opened() async throws -> AppModel {
        let folder = URL.temporaryDirectory.appending(path: UUID().uuidString)
        addTeardownBlock { try? FileManager.default.removeItem(at: folder) }
        let app = AppModel(languages: ["en"]) {
            try await Session.open(.thisDevice(backend: .unit, folder: folder, address: "127.0.0.1:9"))
        }
        await app.open()
        return app
    }

    private func until(_ what: String, line: UInt = #line, _ holds: () -> Bool) async throws {
        for _ in 0..<1000 where !holds() { try await Task.sleep(for: .milliseconds(10)) }
        XCTAssertTrue(holds(), what, line: line)
    }

    func testALookAtAnotherAppKeepsTheConnection() async throws {
        let app = try await opened()
        let leaving = Leaving(app, grace: time.grace, tick: .milliseconds(5))
        leaving.leave()
        try await Task.sleep(for: .milliseconds(100))
        XCTAssertEqual(time.hasEnded, 0, "the time is not over")
        leaving.comeBack()
        XCTAssertEqual(time.hasEnded, 1)
        // It is over for the one before, and nothing closes now.
        time.left = 1
        try await Task.sleep(for: .milliseconds(50))
        XCTAssertEqual(time.hasEnded, 1)
        await app.session?.close()
    }

    func testTheConnectionClosesBeforeTheTimeIsOver() async throws {
        let app = try await opened()
        let leaving = Leaving(app, grace: time.grace, tick: .milliseconds(5))
        leaving.leave()
        // The system tells it twice in some cases.
        leaving.leave()
        XCTAssertEqual(time.hasBegun, 1)
        time.left = Leaving.margin
        try await until("the rest is given back") { self.time.hasEnded == 1 }
        leaving.comeBack()
        // And again.
        time.left = 30
        leaving.leave()
        XCTAssertEqual(time.hasBegun, 2)
        leaving.comeBack()
        await app.session?.close()
    }

    func testTheSystemEndsTheTimeSooner() async throws {
        let app = try await opened()
        let leaving = Leaving(app, grace: time.grace, tick: .seconds(60))
        leaving.leave()
        time.expired?()
        try await until("the rest is given back") { self.time.hasEnded == 1 }
        leaving.comeBack()
        await app.session?.close()
    }

    func testTheEndOfTheAppWaitsForTheMachine() async throws {
        let app = try await opened()
        let clock = ContinuousClock()
        let took = clock.measure { Leaving(app, grace: time.grace).end() }
        XCTAssertLessThan(took, .seconds(3.4), "the connection was closed, and not given up")
        await app.session?.close()
    }
}
