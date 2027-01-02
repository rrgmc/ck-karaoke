import SwiftUI

/// Everything that the player's controls can ask for.
enum PlayerAction: Hashable {
    case pause, next, skip, stop, `repeat`
    /// One step, up or down.
    case key(up: Bool), tempo(up: Bool)
    case resetKey, resetTempo
    /// One of the unit's thirteen positions, up or down. The Go core knows which level that is.
    case level(Level, up: Bool)
    /// The unit has a switch for the guide melody and does not tell which way it stands.
    case melody

    enum Level: CaseIterable {
        case song, mic, echo
    }
}

/// One closure takes every press, and answers whether it went well when the unit has answered.
typealias PlayerHandler = @MainActor (PlayerAction) async -> Bool

/// What is on, as every view of the player shows it.
struct NowPlaying: Equatable {
    /// The song's title, or the sentence for no song.
    let title: String
    var artist = ""
    /// As the person reads it, such as `#1001`.
    var number = ""
    /// Such as `1:12`. The unit does not tell how long a song is.
    var position: String?
    /// A line of less weight, such as what comes next while nothing plays.
    var hint: String?
    /// The lines on the screen of the unit now, two at most.
    var lyrics: [String] = []
}

/// Everything on the *Now* tab: the song and its lyrics, the transport, and the unit's mixer.
///
/// **While the unit is away, give it `isAway`**: everything stays in its place, and nothing can be pressed.
struct PlayerCard: View {
    /// The unit's own controls. A queue manager offers none of them, and then the card has no mixer.
    struct Mixer: Equatable {
        /// The least and the most of both.
        static let steps = -6...6

        let key: Int
        let tempo: Int
        /// From 0 to 100, or none while the unit has not told.
        let song: Int?
        let mic: Int?
        let echo: Int?

        func level(_ level: PlayerAction.Level) -> Int? {
            switch level {
            case .song: song
            case .mic: mic
            case .echo: echo
            }
        }
    }

    let now: NowPlaying
    var mixer: Mixer?
    /// The star of the song. None while nothing plays.
    var star: StarButton?
    var isAway = false
    let act: PlayerHandler

    @Environment(\.words) private var words

    var body: some View {
        VStack(spacing: 14) {
            song
            TransportTiles(hasNext: mixer != nil, act: act)
            if let mixer { controls(mixer) }
        }
        .disabled(isAway)
    }

    private var song: some View {
        VStack(spacing: 8) {
            VStack(spacing: 2) {
                Text(verbatim: now.title).font(.title2.weight(.semibold)).foregroundStyle(Color(.text))
                let line = [now.artist, now.number].filter { !$0.isEmpty }.joined(separator: " · ")
                if !line.isEmpty { Text(verbatim: line).foregroundStyle(Color(.textDim)) }
                if let hint = now.hint { Text(verbatim: hint).foregroundStyle(Color(.textDim)) }
            }
            .font(.label)
            .multilineTextAlignment(.center)
            .fixedSize(horizontal: false, vertical: true)
            .accessibilityElement(children: .combine)
            HStack(spacing: 12) {
                if let position = now.position {
                    Text(verbatim: position)
                        .font(.title.monospacedDigit())
                        .foregroundStyle(Color(.text))
                }
                star
            }
            if !now.lyrics.isEmpty { LyricLines(lines: now.lyrics) }
        }
        .frame(maxWidth: .infinity)
    }

    private func controls(_ mixer: Mixer) -> some View {
        VStack(spacing: 0) {
            StepRow(
                name: words("Key"), value: mixer.key, range: Mixer.steps, reset: { send(.resetKey) },
                step: { send(.key(up: $0)) })
            StepRow(
                name: words("Tempo"), value: mixer.tempo, range: Mixer.steps, reset: { send(.resetTempo) },
                step: { send(.tempo(up: $0)) })
            ForEach(PlayerAction.Level.allCases, id: \.self) { level in
                LevelRow(name: name(of: level), level: mixer.level(level)) { send(.level(level, up: $0)) }
            }
            ControlRow(label: words("Melody")) {
                PressButton(title: words("Toggle")) { await act(.melody) }
            }
        }
    }

    private func name(of level: PlayerAction.Level) -> String {
        switch level {
        case .song: words("Song")
        case .mic: words("Mic")
        case .echo: words("Echo")
        }
    }

    private func send(_ action: PlayerAction) {
        Task { _ = await act(action) }
    }
}

/// The lyrics that the unit shows now. They keep the height of two lines, so that the controls under them stay
/// where the finger is.
struct LyricLines: View {
    let lines: [String]

    var body: some View {
        VStack(spacing: 2) {
            ForEach(0..<2, id: \.self) { line in
                Text(verbatim: lines.indices.contains(line) ? lines[line] : " ")
                    .font(line == 0 ? .body.weight(.semibold) : .body)
                    .foregroundStyle(Color(line == 0 ? .text : .textDim))
            }
        }
        .multilineTextAlignment(.center)
        .frame(maxWidth: .infinity)
        .padding(.horizontal, 12)
        .padding(.vertical, 10)
        .background(Color(.surface), in: .rect(cornerRadius: 12))
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(lines.joined(separator: ", "))
    }
}

/// Pause, next, skip, stop and repeat, as equal tiles with a name on each: nobody can take back a press on one.
/// Each shows how its own press stands.
struct TransportTiles: View {
    /// A queue manager has no *next* beside *skip*.
    var hasNext = true
    let act: PlayerHandler

    @Environment(\.words) private var words
    @Environment(\.dynamicTypeSize) private var textSize

    var body: some View {
        // No lazy grid: it would take its height from the first tiles alone.
        let layout =
            textSize.isAccessibilitySize
            ? AnyLayout(VStackLayout(spacing: 6)) : AnyLayout(HStackLayout(spacing: 6))
        layout {
            TransportTile(title: words("Pause"), icon: .pause, kind: .main) { await act(.pause) }
            if hasNext {
                TransportTile(title: words("Next"), icon: .next) { await act(.next) }
            }
            TransportTile(title: words("Skip"), icon: .skip) { await act(.skip) }
            TransportTile(title: words("Stop"), icon: .stop) { await act(.stop) }
            TransportTile(title: words("Repeat"), icon: .repeat) { await act(.repeat) }
        }
        // The tiles are the first to give way in a stack with too little height, and their words then stand over
        // the edge.
        .fixedSize(horizontal: false, vertical: true)
    }
}

private struct TransportTile: View {
    let title: String
    let icon: ImageResource
    var kind = ButtonKind.soft
    let perform: @MainActor () async -> Bool

    @State private var press = Press()
    @Environment(\.dynamicTypeSize) private var textSize

    var body: some View {
        // Beside each other at the largest sizes, where the tiles are a column.
        let layout =
            textSize.isAccessibilitySize
            ? AnyLayout(HStackLayout(spacing: 12)) : AnyLayout(VStackLayout(spacing: 4))
        Button { press.run(perform) } label: {
            layout {
                PhaseMark(icon: icon, phase: press.phase, size: 24)
                Text(verbatim: title)
                    .lineLimit(1)
                    .minimumScaleFactor(0.6)
                    // It shrinks for a narrow tile alone, and never for a height that is a fraction too small.
                    .fixedSize(horizontal: false, vertical: true)
            }
        }
        .buttonStyle(.remote(kind, .tile))
        .help(title)
    }
}

/// A name, and its control at the other end, or under it where the two do not fit on one line.
struct ControlRow<Control: View>: View {
    let label: String
    @ViewBuilder let control: Control

    var body: some View {
        VStack(spacing: 0) {
            RowLine()
            ViewThatFits(in: .horizontal) {
                HStack(spacing: 12) {
                    name.fixedSize()
                    Spacer(minLength: 0)
                    // At its own width, or the row would break a short word to fit.
                    control.fixedSize()
                }
                VStack(alignment: .leading, spacing: 4) {
                    name
                    control
                }
            }
            .frame(maxWidth: .infinity, minHeight: touchTarget, alignment: .leading)
            .padding(.vertical, 5)
        }
    }

    private var name: some View {
        Text(verbatim: label).font(.body.weight(.medium)).foregroundStyle(Color(.text))
    }
}

/// Key and tempo: minus, value and plus in one pill, with the way back to zero beside it.
struct StepRow: View {
    let name: String
    let value: Int
    let range: ClosedRange<Int>
    let reset: () -> Void
    /// One step, up or down.
    let step: (_ up: Bool) -> Void

    @Environment(\.words) private var words

    var body: some View {
        ControlRow(label: name) {
            ViewThatFits(in: .horizontal) {
                HStack(spacing: 8) {
                    back
                    stepper
                }
                VStack(alignment: .leading, spacing: 4) {
                    stepper
                    back
                }
            }
        }
    }

    /// In its place at zero too, where it is gray, so that no button moves.
    private var back: some View {
        Button(action: reset) { Text(verbatim: words("reset")).font(.detail.weight(.semibold)) }
            .buttonStyle(.remote(.plain))
            .disabled(value == 0)
            .accessibilityLabel("\(name), \(words("reset"))")
    }

    private var stepper: some View {
        StepPill(
            name: name, value: value < 0 ? "−\(-value)" : value > 0 ? "+\(value)" : "0",
            canGoDown: value > range.lowerBound, canGoUp: value < range.upperBound, step: step)
    }
}

/// A volume or the echo: the same pill, with a bar under the value that shows the level at a glance.
///
/// **It has no slider.** The unit has thirteen positions, and each press goes one on. While the level is not
/// known, there is no next position, so neither button does anything.
struct LevelRow: View {
    let name: String
    /// From 0 to 100, or none while the unit has not told.
    let level: Int?
    /// One position, up or down.
    let step: (_ up: Bool) -> Void

    var body: some View {
        ControlRow(label: name) {
            StepPill(
                name: name, value: level.map(String.init) ?? "—", fraction: level.map { Double($0) / 100 } ?? 0,
                canGoDown: (level ?? 0) > 0, canGoUp: (level ?? 100) < 100, step: step)
        }
    }
}

/// Minus, value and plus. **It is the app's own, and not the system's `Stepper`**, whose two halves are 47 by 32
/// points and which has no room for the value.
private struct StepPill: View {
    let name: String
    let value: String
    /// How full the bar under the value is, or none for no bar.
    var fraction: Double?
    let canGoDown: Bool
    let canGoUp: Bool
    let step: (_ up: Bool) -> Void

    @ScaledMetric private var valueWidth = besideText(52)

    var body: some View {
        HStack(spacing: 0) {
            side(.minus, "−", canGoDown) { step(false) }
            StepValue(text: value, fraction: fraction)
                .frame(width: valueWidth)
                .accessibilityElement(children: .ignore)
                .accessibilityLabel(name)
                .accessibilityValue(value)
            side(.plus, "+", canGoUp) { step(true) }
        }
        .background(Color(.surface), in: .capsule)
    }

    private func side(
        _ icon: ImageResource, _ sign: String, _ isEnabled: Bool, _ action: @escaping () -> Void
    ) -> some View {
        Button(action: action) { Mark(icon) }
            .buttonStyle(StepButtonStyle())
            .disabled(!isEnabled)
            .accessibilityLabel("\(name) \(sign)")
            // Said again after each press, so nobody has to go and look for it.
            .accessibilityValue(value)
            .help("\(name) \(sign)")
    }
}

/// The value between the two buttons, dimmed with them.
private struct StepValue: View {
    let text: String
    let fraction: Double?

    @Environment(\.isEnabled) private var isEnabled

    var body: some View {
        VStack(spacing: 2) {
            Text(verbatim: text)
                .font(.body.weight(.semibold).monospacedDigit())
                .foregroundStyle(Color(.text))
                .fixedSize()
            if let fraction {
                Capsule().fill(Color(.divider))
                    .overlay(alignment: .leading) {
                        Rectangle().fill(Color(.action)).scaleEffect(x: min(max(fraction, 0), 1), anchor: .leading)
                    }
                    .clipShape(.capsule)
                    .frame(height: 4)
                    .padding(.horizontal, 4)
            }
        }
        .opacity(isEnabled ? 1 : 0.4)
    }
}

/// A white disc on the pill. In the dark set it is the tint of any other button.
private struct StepButtonStyle: ButtonStyle {
    @Environment(\.isEnabled) private var isEnabled
    @Environment(\.colorScheme) private var colorScheme
    @ScaledMetric private var side = besideText(38)

    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .foregroundStyle(Color(.actionText))
            .frame(width: min(side, 64), height: min(side, 64))
            .background(
                Color(configuration.isPressed ? .actionSoftPressed : colorScheme == .dark ? .actionSoft : .raised),
                in: .circle)
            .pointed(in: .circle)
            .shadow(color: .black.opacity(0.18), radius: 1.5, y: 1)
            .opacity(isEnabled ? 1 : 0.4)
            .frame(minWidth: touchTarget, minHeight: touchTarget)
            .contentShape(.rect)
    }
}

#if DEBUG
struct PlayerSamples: View {
    var body: some View {
        VStack(spacing: 48) {
            LivePlayer()
            // A long title, in Portuguese, at the ends of each range.
            PlayerCard(
                now: .init(
                    title: "Quando a Chuva Voltar Pela Janela da Cozinha e Molhar Todas as Partituras",
                    artist: "Orquestra Popular dos Amigos do Bairro de Cima", number: "#10388", position: "11:07",
                    lyrics: [
                        "Quando a chuva voltar pela janela da cozinha eu vou cantar devagar",
                        "e molhar todas as partituras que ficaram na mesa",
                    ]),
                mixer: .init(key: -6, tempo: 6, song: 100, mic: 0, echo: nil), star: Samples.star(isOn: false),
                act: { _ in true }
            )
            .environment(\.words, Samples.portuguese)
            // Nothing plays, and the unit is away.
            PlayerCard(
                now: .init(title: "Nothing playing", hint: "Up next: Harbor"),
                mixer: .init(key: 0, tempo: 0, song: 75, mic: 66, echo: 50), isAway: true, act: { _ in true })
            // A queue manager, which offers no mixer.
            PlayerCard(
                now: .init(
                    title: "Rua Sem Fim", artist: "Banda Maré Alta", number: "#2044", position: "0:31"),
                star: Samples.star(isOn: false), act: { _ in true })
        }
    }
}

/// A card that answers, so that every control can be tried. *Stop* fails.
private struct LivePlayer: View {
    @State private var key = 2
    @State private var tempo = 0
    @State private var levels: [PlayerAction.Level: Int] = [.song: 91, .mic: 66, .echo: 25]
    @State private var isFavorite = true

    var body: some View {
        PlayerCard(
            now: .init(
                title: "Paper Lanterns", artist: "The Tin Sparrows", number: "#1001", position: "1:12",
                lyrics: ["Paper lanterns on the water", "drifting slowly out of sight"]),
            mixer: .init(
                key: key, tempo: tempo, song: levels[.song], mic: levels[.mic], echo: levels[.echo]),
            star: Samples.star(isOn: isFavorite) { isFavorite.toggle() }
        ) { action in
            switch action {
            case .key(let up): key += up ? 1 : -1
            case .tempo(let up): tempo += up ? 1 : -1
            case .resetKey: key = 0
            case .resetTempo: tempo = 0
            case .level(let level, let up): levels[level] = min(max((levels[level] ?? 50) + (up ? 8 : -8), 0), 100)
            case .pause, .next, .skip, .stop, .repeat, .melody:
                try? await Task.sleep(for: .seconds(1))
            }
            return action != .stop
        }
    }
}

#Preview("Light") { PlayerSamples().sample(.light) }
#Preview("Dark") { PlayerSamples().sample(.dark) }
#Preview("Largest text") { PlayerSamples().sample(.largest) }
#endif
