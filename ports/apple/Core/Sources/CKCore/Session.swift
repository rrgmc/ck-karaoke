import Foundation

/// The app without its screen: the machine, the songs, the favorites and the queue, in Go.
///
/// Its methods are in `Generated/Steps.swift`, one for each step. All of them may be called from any thread. An
/// `async` one waits on a thread of its own, never on one of Swift's, so that Go may take its time.
///
/// ```swift
/// let session = try await Session.open(.thisDevice(backend: .unit, folder: folder))
/// let page = try await session.browse(request: BrowseRequest(mode: .songs, text: "moon"))
/// for await update in session.updates {
///     if case .queue(let queue) = update { show(queue) }
/// }
/// ```
///
/// **Keep the session as long as the app runs, and close it before another one opens in the same folder.** A
/// session that nobody holds closes by itself.
public final class Session: Sendable {
    private let core: Core

    private init(_ core: Core) { self.core = core }

    deinit {
        let core = core
        // It waits for the machine, and this may be the main thread.
        Core.calls.async { core.close() }
    }

    /// Opens the data folder and starts to look for the machine. It answers before anything is found: `updates`
    /// says what happens.
    public static func open(_ options: SessionOptions) async throws(SessionError) -> Session {
        Session(Core(try await onCalls { () throws(SessionError) in try Core.open(options) }))
    }

    /// Closes the connection to the machine and everything else, and answers when that is done. It ends the
    /// calls that still run. A later call fails with `Code.closed`.
    public func close() async {
        let core = core
        await withCheckedContinuation { done in
            Core.calls.async {
                core.close()
                done.resume()
            }
        }
    }

    /// What changed, until the session closes. **A loop first gets everything as it is now**, in no fixed
    /// order. A slow loop skips to the newest of each kind and misses nothing that still holds.
    ///
    /// Have one loop at a time, such as in the app's model: two would share the updates between them.
    public var updates: AsyncStream<Update> {
        tellAll()
        let core = core
        return AsyncStream(unfolding: { await core.next() })
    }
}

/// The calls of the generated methods.
extension Session {
    struct NoValues: Encodable {}

    func call<Answer: Decodable & Sendable>(
        _ step: String, _ values: some Encodable & Sendable
    ) async throws(SessionError) -> Answer {
        let core = core
        return try await Self.onCalls { () throws(SessionError) in try core.call(step, values) }
    }

    func run(_ step: String, _ values: some Encodable & Sendable) async throws(SessionError) {
        let core = core
        try await Self.onCalls { () throws(SessionError) in _ = try core.answer(step, values, Nothing.self) }
    }

    /// For a step that never waits, so the main thread may call it.
    func callNow<Answer: Decodable>(_ step: String, _ values: some Encodable) -> Answer? {
        try? core.call(step, values)
    }

    func runNow(_ step: String, _ values: some Encodable) {
        _ = try? core.answer(step, values, Nothing.self)
    }

    /// For a step without a session.
    static func callNow<Answer: Decodable>(_ step: String, _ values: some Encodable) -> Answer? {
        try? Core(0).call(step, values)
    }

    private static func onCalls<Answer: Sendable>(
        _ work: @escaping @Sendable () throws(SessionError) -> Answer
    ) async throws(SessionError) -> Answer {
        let result: Result<Answer, SessionError> = await withCheckedContinuation { done in
            Core.calls.async {
                done.resume(returning: Result { () throws(SessionError) in try work() })
            }
        }
        return try result.get()
    }
}

/// The type of a value that no step gives.
private struct Nothing: Decodable {}
