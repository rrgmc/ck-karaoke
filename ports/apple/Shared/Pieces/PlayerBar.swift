import SwiftUI

/// What plays, along the bottom of a wide screen, always visible.
///
/// **It has no transport**: this bar is on every screen, and a press there would stop somebody's song by a slip.
struct PlayerBar: View {
    let now: NowPlaying
    /// Opens the whole card. Without it the place of the button stays empty, for the screen that shows the card
    /// already.
    let open: (() -> Void)?

    @Environment(\.words) private var words
    @Environment(\.dynamicTypeSize) private var textSize

    var body: some View {
        HStack(spacing: 16) {
            Mark(.note, size: 24).foregroundStyle(Color(.nowMark))
            VStack(alignment: .leading, spacing: 2) {
                Text(verbatim: now.title).font(.headline).foregroundStyle(Color(.text))
                let line = now.hint ?? [now.artist, now.number].filter { !$0.isEmpty }.joined(separator: " · ")
                if !line.isEmpty { Text(verbatim: line).font(.label).foregroundStyle(Color(.textDim)) }
            }
            // Shortened, so that the bar keeps its height. The card shows the whole of a long title.
            .lineLimit(textSize.isAccessibilitySize ? 2 : 1)
            .frame(maxWidth: .infinity, alignment: .leading)
            if let position = now.position {
                Text(verbatim: position)
                    .font(.title3.monospacedDigit())
                    .foregroundStyle(Color(.text))
                    .fixedSize()
            }
            IconButton(label: words("Now Playing"), icon: .unfolded, kind: .soft, action: open ?? {})
                .opacity(open == nil ? 0 : 1)
                .disabled(open == nil)
                .accessibilityHidden(open == nil)
        }
        .padding(.horizontal, 16)
        .padding(.vertical, 8)
        .frame(minHeight: playerBarHeight)
        .background(Color(.raised), ignoresSafeAreaEdges: [.bottom, .horizontal])
        .overlay(alignment: .top) { RowLine() }
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("player-bar")
    }
}

/// The least height of the bar, the same while the unit is away, so that no list changes its height.
private let playerBarHeight: CGFloat = 64

/// What is said while the unit does not answer.
enum PlayerGap: Equatable {
    /// With nothing to report yet.
    case trying(String)
    case lost(reason: String, detail: String?)
}

/// What stands in the place of `PlayerBar` while there is no unit to play on.
struct PlayerAwayBar: View {
    let gap: PlayerGap

    var body: some View {
        HStack(spacing: 12) {
            switch gap {
            case .trying(let text):
                ProgressView().controlSize(.small)
                Text(verbatim: text).foregroundStyle(Color(.textDim))
            case .lost(let reason, let detail):
                Mark(.alert, size: 24).foregroundStyle(Color(.alert))
                VStack(alignment: .leading, spacing: 2) {
                    Text(verbatim: reason).fontWeight(.semibold).foregroundStyle(Color(.text))
                    if let detail { Text(verbatim: detail).font(.detail).foregroundStyle(Color(.text)) }
                }
            }
        }
        .padding(.vertical, 8)
        .frame(maxWidth: .infinity, minHeight: playerBarHeight, alignment: .leading)
        .padding(.horizontal, 16)
        .background(ground, ignoresSafeAreaEdges: [.bottom, .horizontal])
        .overlay(alignment: .top) { RowLine() }
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("player-away")
        .onChange(of: gap, initial: true) {
            if case .lost(let reason, _) = gap { AccessibilityNotification.Announcement(reason).post() }
        }
    }

    private var ground: Color {
        if case .lost = gap { Color(.alertSoft) } else { Color(.raised) }
    }
}

#if DEBUG
struct PlayerBarSamples: View {
    var body: some View {
        VStack(spacing: 24) {
            PlayerBar(
                now: .init(
                    title: "Paper Lanterns", artist: "The Tin Sparrows", number: "#1001", position: "1:12"), open: {})
            PlayerBar(
                now: .init(
                    title: "Quando a Chuva Voltar Pela Janela da Cozinha e Molhar Todas as Partituras",
                    artist: "Orquestra Popular dos Amigos do Bairro de Cima", number: "#10388", position: "11:07"),
                open: {})
            PlayerBar(now: .init(title: "Nothing playing", hint: "Up next: Harbor"), open: nil)
            PlayerAwayBar(gap: .trying("Looking for a karaoke device on this network…"))
            PlayerAwayBar(gap: .lost(reason: "Aparelho desconectado", detail: "tentando de novo em 192.0.2.7"))
        }
        // To the edges, as on a screen.
        .padding(.horizontal, -16)
    }
}

#Preview("Light", traits: .landscapeLeft) { PlayerBarSamples().sample(.light) }
#Preview("Dark", traits: .landscapeLeft) { PlayerBarSamples().sample(.dark) }
#Preview("Largest text", traits: .landscapeLeft) { PlayerBarSamples().sample(.largest) }
#endif
