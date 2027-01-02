import Observation
import SwiftUI

/// Where a press on a button stands. The button shows it in the place of its icon.
enum PressPhase: Equatable {
    case idle
    /// The unit has not answered yet.
    case working
    case done
    case failed
}

/// One button's presses: one at a time, and each with its answer on the button for a moment.
@MainActor @Observable
final class Press {
    private(set) var phase = PressPhase.idle

    /// How long a press may take before the button shows that it works. A shorter one would only flicker.
    private let patience: Duration
    /// How long the answer stays.
    private let stay: Duration
    private var isBusy = false
    /// Counts the presses, so that an older answer does not clear a newer one.
    private var turn = 0

    init(patience: Duration = .milliseconds(300), stay: Duration = .milliseconds(1500)) {
        self.patience = patience
        self.stay = stay
    }

    /// Does `work`, which tells whether it went well. A press that comes before the answer does nothing.
    @discardableResult
    func run(_ work: @escaping @MainActor () async -> Bool) -> Task<Void, Never>? {
        guard !isBusy else { return nil }
        isBusy = true
        turn += 1
        let mine = turn
        phase = .idle
        return Task {
            let waiting = Task {
                if (try? await Task.sleep(for: patience)) != nil { phase = .working }
            }
            let isDone = await work()
            waiting.cancel()
            isBusy = false
            phase = isDone ? .done : .failed
            try? await Task.sleep(for: stay)
            if mine == turn { phase = .idle }
        }
    }
}

/// A button with words that waits for an answer, and shows it.
struct PressButton: View {
    let title: String
    var icon: ImageResource?
    var kind = ButtonKind.soft
    var form = ButtonForm.pill
    /// Answers whether it went well.
    let perform: @MainActor () async -> Bool

    @State private var press = Press()

    var body: some View {
        Button { press.run(perform) } label: { PhaseLabel(title: title, icon: icon, phase: press.phase) }
            .buttonStyle(.remote(kind, form))
    }
}

/// The words of a button, and how its press stands. **The button keeps its width**: without an icon, the mark
/// takes the place of the words for a moment.
struct PhaseLabel: View {
    let title: String
    var icon: ImageResource?
    var phase = PressPhase.idle

    var body: some View {
        HStack(spacing: 6) {
            if let icon { PhaseMark(icon: icon, phase: phase, size: 18) }
            Text(verbatim: title).opacity(icon == nil && phase != .idle ? 0 : 1)
        }
        .overlay {
            if icon == nil, phase != .idle { PhaseMark(icon: .check, phase: phase, size: 18) }
        }
    }
}

/// The system's small spinner, in the color of the button's words. It keeps its size in the largest text, where it
/// would stand over the edge of a round button.
struct Spinner: View {
    var body: some View {
        ProgressView().controlSize(.small).dynamicTypeSize(.large)
    }
}

/// An icon, or how the press on it stands.
struct PhaseMark: View {
    let icon: ImageResource
    let phase: PressPhase
    var size: CGFloat = 20

    var body: some View {
        switch phase {
        case .idle: Mark(icon, size: size)
        case .working: Spinner().frame(height: besideText(size))
        case .done: Mark(.check, size: size)
        case .failed: Mark(.alert, size: size)
        }
    }
}
