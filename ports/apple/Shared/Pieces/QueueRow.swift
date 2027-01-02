import SwiftUI

/// A song in the queue: its place, who asked for it, and the buttons that move and remove it.
///
/// A song that waits for the host, or that this phone asked for, is the same row without a place and with a
/// `note`.
struct QueueRow: View {
    struct Entry: Equatable {
        /// The place, from 1. None for a request that is not in the queue.
        var place: Int?
        let title: String
        var artist = ""
        /// As the person reads it, such as `#1001`.
        var number = ""
        /// Who asked for it.
        var singer = ""
        /// Where a request stands, such as `waiting for the host`.
        var note = ""
        var isFavorite = false
    }

    let entry: Entry
    let star: StarButton.Labels
    /// None for a song that is not in the song list: it has no star.
    var openStar: (() -> Void)?
    var filing: RowPopover?
    var actions: [RowAction] = []
    var state = RowState.idle

    @Environment(\.dynamicTypeSize) private var textSize
    @ScaledMetric(relativeTo: .body) private var placeWidth: CGFloat = 24

    var body: some View {
        let isLarge = textSize.isAccessibilitySize
        HStack(alignment: .firstTextBaseline, spacing: 10) {
            if let place = entry.place, !isLarge {
                placeText(place).frame(minWidth: placeWidth, alignment: .trailing)
            }
            VStack(alignment: .leading, spacing: isLarge ? 8 : 0) {
                VStack(alignment: .leading, spacing: 2) {
                    if isLarge, let place = entry.place { placeText(place) }
                    Text(verbatim: entry.title)
                        .font(.headline)
                        .foregroundStyle(Color(.text))
                        .fixedSize(horizontal: false, vertical: true)
                }
                // One stop for VoiceOver, with everything the row says.
                .accessibilityElement(children: .ignore)
                .accessibilityLabel(spoken)
                DetailsAndButtons(isTogether: !isLarge, isLeading: isLarge, overhang: isAnswered ? 0 : 4) {
                    details(isLarge: isLarge)
                    if let openStar {
                        StarButton(isOn: entry.isFavorite, labels: star, filing: filing, press: openStar)
                    }
                    RowActions(actions: actions, state: state, subject: entry.title)
                }
            }
        }
        .padding(.vertical, 6)
        .frame(maxWidth: .infinity, minHeight: rowHeight, alignment: .leading)
    }

    private var isAnswered: Bool { if case .answered = state { true } else { false } }

    private func details(isLarge: Bool) -> some View {
        VStack(alignment: .leading, spacing: 1) {
            let first = [entry.artist, entry.number].filter { !$0.isEmpty }.joined(separator: " · ")
            if !first.isEmpty { Text(verbatim: first) }
            if !entry.singer.isEmpty {
                Text(verbatim: entry.singer).fontWeight(.semibold).foregroundStyle(Color(.actionText))
            }
            if !entry.note.isEmpty { Text(verbatim: entry.note).foregroundStyle(Color(.now)) }
        }
        .font(.detail)
        .foregroundStyle(Color(.textDim))
        .lineLimit(isLarge ? nil : 1)
        .accessibilityHidden(true)
    }

    private func placeText(_ place: Int) -> some View {
        Text(verbatim: "\(place)")
            .font(.body.monospacedDigit())
            .foregroundStyle(Color(.textDim))
            .accessibilityHidden(true)
    }

    private var spoken: String {
        ([entry.place.map(String.init) ?? "", entry.title, entry.artist, entry.singer, entry.note, entry.number])
            .filter { !$0.isEmpty }.joined(separator: ", ")
    }
}

extension View {
    /// Removes the row by a swipe as well. The button on the row stays, because nobody sees a swipe.
    @ViewBuilder func swipeRemoves(_ action: RowAction?) -> some View {
        if let action, action.isEnabled, action.unavailable == nil {
            swipeActions(edge: .trailing) {
                Button(action: action.perform) { Text(verbatim: action.title) }.tint(Color(.alert))
            }
        } else {
            self
        }
    }
}

#if DEBUG
struct QueueRowSamples: View {
    private let star = SongRow.Labels(Words()).star

    var body: some View {
        VStack(spacing: 0) {
            row(
                .init(place: 1, title: "Paper Lanterns", artist: "The Tin Sparrows", number: "#1001", singer: "Ana"),
                Samples.queueActions(isFirst: true))
            row(
                .init(
                    place: 2, title: "Rua Sem Fim", artist: "Banda Maré Alta", number: "#2044", singer: "Beto",
                    isFavorite: true), Samples.queueActions())
            row(.init(place: 3, title: "Harbor", artist: "Copper Lake", number: "#12"), Samples.queueActions())
            row(
                .init(place: 4, title: "Kite Season", artist: "Nell Harrow", number: "#1204", singer: "Nina"),
                Samples.queueActions(), .working("up"))
            row(
                .init(place: 5, title: "Winter Ferry", artist: "Copper Lake", number: "#412"),
                Samples.queueActions(), .answered(.init(text: "removed", level: .plain)))
            row(
                .init(
                    place: 114,
                    title: "Quando a Chuva Voltar Pela Janela da Cozinha e Molhar Todas as Partituras (Ao Vivo)",
                    artist: "Orquestra Popular dos Amigos do Bairro de Cima e Convidados", number: "#10388",
                    singer: "Maria Eduarda da Conceição"), Samples.queueActions(isLast: true))
            // What this phone asked a queue manager for, and a request in front of the host.
            row(
                .init(title: "Glass Mountain", artist: "Copper Lake", note: "in the queue, number 2"),
                [Samples.queueActions()[2]])
            row(
                .init(title: "Neon Orchard", artist: "The Tin Sparrows", singer: "Otto", note: "waiting for the host"),
                Samples.hostActions, hasStar: false)
        }
    }

    private func row(
        _ entry: QueueRow.Entry, _ actions: [RowAction], _ state: RowState = .idle, hasStar: Bool = true
    ) -> some View {
        VStack(spacing: 0) {
            QueueRow(entry: entry, star: star, openStar: hasStar ? {} : nil, actions: actions, state: state)
            RowLine()
        }
    }
}

#Preview("Light") { QueueRowSamples().sample(.light) }
#Preview("Dark") { QueueRowSamples().sample(.dark) }
#Preview("Largest text") { QueueRowSamples().sample(.largest) }
#endif
