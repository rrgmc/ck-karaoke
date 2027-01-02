import CKCoreC
import Foundation

/// The C functions of `ckcore.h` with Swift values. Each waits until Go is done.
struct Core: Sendable {
    /// Where the calls wait. A queue of its own may have as many threads as there are calls. Swift's own threads
    /// are as many as the processor's cores, and a few waiting calls would stop the whole app.
    static let calls = DispatchQueue(label: "ckcore.calls", qos: .userInitiated, attributes: .concurrent)

    /// The number of the session, or 0 for none.
    private let session: Int64
    /// One wait at a time.
    private let waits = DispatchQueue(label: "ckcore.updates", qos: .userInitiated)

    init(_ session: Int64) { self.session = session }

    static func open(_ options: SessionOptions) throws(SessionError) -> Int64 {
        struct Opened: Decodable { let session: Int64 }
        let text = try text(options)
        guard let opened = try read(CKOpen(text), as: Opened.self) else { throw .noAnswer }
        return opened.session
    }

    func close() { CKFree(CKClose(session)) }

    func call<Value: Decodable>(_ step: String, _ values: some Encodable) throws(SessionError) -> Value {
        guard let value = try answer(step, values, Value.self) else { throw .noAnswer }
        return value
    }

    /// The answer of a step, or nil when it has none.
    func answer<Value: Decodable>(
        _ step: String, _ values: some Encodable, _ type: Value.Type
    ) throws(SessionError) -> Value? {
        let text = try Self.text(values)
        return try Self.read(CKCall(session, step, text), as: type)
    }

    /// The next update, or nil when the session closed or the task is canceled.
    func next() async -> Update? {
        while !Task.isCancelled {
            let update: Result<Update?, SessionError> = await withTaskCancellationHandler {
                await withCheckedContinuation { done in
                    waits.async {
                        done.resume(returning: Result { () throws(SessionError) in
                            try Self.read(CKNext(session), as: Update.self)
                        })
                    }
                }
            } onCancel: {
                CKFree(CKCall(session, "stopWaiting", ""))
            }
            switch update {
            case .success(let update): return update
            // The end of the loop before this one can arrive late. This one goes on then.
            case .failure(let error) where error.code == .canceled: continue
            case .failure: return nil
            }
        }
        return nil
    }

    private static func text(_ values: some Encodable) throws(SessionError) -> String {
        do {
            return String(decoding: try JSONEncoder().encode(values), as: UTF8.self)
        } catch {
            throw SessionError(code: .badInput, said: "\(error)")
        }
    }

    private struct Answer<Value: Decodable>: Decodable {
        let value: Value?
        let error: SessionError?
    }

    /// Reads an answer and gives its memory back.
    private static func read<Value: Decodable>(
        _ pointer: UnsafeMutablePointer<CChar>?, as type: Value.Type
    ) throws(SessionError) -> Value? {
        guard let pointer else { throw .noAnswer }
        defer { CKFree(pointer) }
        let answer: Answer<Value>
        do {
            answer = try JSONDecoder().decode(Answer<Value>.self, from: Data(bytes: pointer, count: strlen(pointer)))
        } catch {
            // The types are generated, so this needs an app and a library of two versions.
            throw SessionError(code: .internal, said: "\(error)")
        }
        if let error = answer.error { throw error }
        return answer.value
    }
}

extension SessionError {
    fileprivate static let noAnswer = SessionError(code: .internal, said: "The core gave no answer.")
}

extension SessionError: LocalizedError {
    public var errorDescription: String? { said }
}
