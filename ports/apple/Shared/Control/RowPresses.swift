import Observation

/// The presses on the buttons of a list's rows: one at a time on each row, and each with its answer in the place of
/// the row's buttons for a moment. It knows a row by the ID of what the row shows, so an answer stays with its song
/// when the list scrolls or changes.
@MainActor @Observable
final class RowPresses<ID: Hashable> {
    private var states: [ID: RowState] = [:]

    /// How long a press may take before its button shows that it works. A shorter one would only flicker.
    private let patience: Duration
    private let stay: Duration
    @ObservationIgnored private var busy: Set<ID> = []
    /// Counts the presses, so that an older answer does not clear a newer one.
    @ObservationIgnored private var turn = 0
    @ObservationIgnored private var turns: [ID: Int] = [:]

    init(patience: Duration = .milliseconds(300), stay: Duration = RowBadge.duration) {
        self.patience = patience
        self.stay = stay
    }

    func state(of id: ID) -> RowState { states[id] ?? .idle }

    /// The row whose press takes long enough to be seen.
    var working: ID? { states.first { if case .working = $0.value { true } else { false } }?.key }

    /// Does `work` for the button `action` of a row, and shows its answer. Without an answer the buttons come back.
    /// A press on a row that still works does nothing.
    @discardableResult
    func run(
        _ action: String, on id: ID, _ work: @escaping @MainActor () async -> RowBadge.Answer?
    ) -> Task<Void, Never>? {
        guard busy.insert(id).inserted else { return nil }
        turn += 1
        let mine = turn
        turns[id] = mine
        return Task {
            let waiting = Task {
                if (try? await Task.sleep(for: patience)) != nil { states[id] = .working(action) }
            }
            let answer = await work()
            waiting.cancel()
            busy.remove(id)
            states[id] = answer.map { .answered($0) }
            if answer != nil { try? await Task.sleep(for: stay) }
            guard turns[id] == mine else { return }
            turns[id] = nil
            states[id] = nil
        }
    }
}
