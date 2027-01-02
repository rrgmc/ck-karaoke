import SwiftUI

/// A song in a list: the title across the row, and its buttons on the line under it.
///
/// **A long list is made of these, so the row is light.** It has no menu, no `contextMenu` and no gesture, and a
/// popover only while its own star is open. It gets its words from the list, which reads them once for all rows.
struct SongRow: View {
    struct Song: Equatable {
        let title: String
        var artist = ""
        /// The song's number, as the person reads it, such as `#1001`.
        let number: String
        var isFavorite = false
    }

    /// The words on the row's buttons, the same for every row.
    struct Labels {
        let star: StarButton.Labels
        /// Its page on YouTube.
        let link: String
        // What the machine does with the song, and why it cannot now.
        let add: String
        let request: String
        let next: String
        let now: String
        let away: String

        init(_ words: Words) {
            star = .init(favorite: words("Add to favorites"), favorited: words("In your favorites"))
            link = words("Find it on YouTube")
            add = words("Add to queue")
            request = words("Request this song")
            next = words("Play next")
            now = words("Play now")
            away = words("Device offline")
        }
    }

    let song: Song
    let labels: Labels
    var star: (() -> Void)?
    /// What the star opened, beside it on a wide screen.
    var filing: RowPopover?
    /// None in the demo, whose songs nobody recorded.
    var link: (() -> Void)?
    /// `+`, and after it the steps that only the ⋯ over the list shows, such as *play now*.
    var actions: [RowAction] = []
    var state = RowState.idle

    @Environment(\.dynamicTypeSize) private var textSize

    var body: some View {
        let isLarge = textSize.isAccessibilitySize
        VStack(alignment: .leading, spacing: isLarge ? 8 : 0) {
            words(isLarge: isLarge)
            DetailsAndButtons(
                isTogether: actions.count < 2 && !isLarge, isLeading: isLarge, overhang: isAnswered ? 0 : 4
            ) {
                details(isLarge: isLarge)
                if let star { StarButton(isOn: song.isFavorite, labels: labels.star, filing: filing, press: star) }
                if let link { IconButton(label: labels.link, icon: .video, action: link) }
                RowActions(actions: actions, state: state)
            }
        }
        .padding(.vertical, 6)
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    private var isAnswered: Bool { if case .answered = state { true } else { false } }

    private func words(isLarge: Bool) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 8) {
            Text(verbatim: song.title)
                .font(.headline)
                .foregroundStyle(Color(.text))
                .fixedSize(horizontal: false, vertical: true)
            Spacer(minLength: 0)
            if !isLarge { number }
        }
        // One stop for VoiceOver, with everything the row says.
        .accessibilityElement(children: .ignore)
        .accessibilityLabel([song.title, song.artist, song.number].filter { !$0.isEmpty }.joined(separator: ", "))
    }

    private func details(isLarge: Bool) -> some View {
        VStack(alignment: .leading, spacing: 1) {
            if isLarge { number }
            Text(verbatim: song.artist)
        }
        .font(.detail)
        .foregroundStyle(Color(.textDim))
        .lineLimit(isLarge ? nil : 1)
        .accessibilityHidden(true)
    }

    private var number: some View {
        Text(verbatim: song.number).font(.detail.monospacedDigit()).foregroundStyle(Color(.textDim))
    }
}

#if DEBUG
struct SongRowSamples: View {
    @State private var isFavorite = true
    @State private var state = RowState.idle

    private let labels = SongRow.Labels(Words())

    var body: some View {
        VStack(spacing: 0) {
            // This one answers, so that the star and the badge can be tried.
            row(
                .init(title: "Paper Lanterns", artist: "The Tin Sparrows", number: "#1001", isFavorite: isFavorite),
                [add(queue)], state, star: { isFavorite.toggle() })
            row(.init(title: "Rua Sem Fim", artist: "Banda Maré Alta", number: "#2044"), [add()])
            row(
                .init(
                    title: "Quando a Chuva Voltar Pela Janela da Cozinha e Molhar Todas as Partituras (Ao Vivo)",
                    artist: "Orquestra Popular dos Amigos do Bairro de Cima e Convidados", number: "#10388",
                    isFavorite: true), [add()])
            row(.init(title: "Winter Ferry", artist: "Copper Lake", number: "#412"), [add()], .working("queue"))
            row(
                .init(title: "Harbor", artist: "Copper Lake", number: "#12"), [add()],
                .answered(.init(text: "queued")))
            row(
                .init(title: "Maré Cheia", artist: "Banda Maré Alta", number: "#7"), [add()],
                .answered(.init(text: "a seguir", level: .now)))
            row(
                .init(title: "Glass Mountain", artist: "Copper Lake", number: "#88"), [add()],
                .answered(.init(text: "queued (not acknowledged)", level: .plain)))
            row(
                .init(title: "Cardboard Crown", artist: "Nell Harrow", number: "#90"), [add()],
                .answered(.init(text: "Device offline", level: .alert)))
            // With the ⋯ over the list on, in a folder.
            row(
                .init(title: "Kite Season", artist: "Nell Harrow", number: "#1204"),
                [add()] + Samples.songExtras + [Samples.songRemoval])
            // The unit is away.
            row(
                .init(title: "Neon Orchard", artist: "The Tin Sparrows", number: "#1002"),
                [add(unavailable: "Device offline")])
        }
    }

    private func add(unavailable: String? = nil, _ perform: @escaping () -> Void = {}) -> RowAction {
        RowAction(
            id: "queue", title: "Add to queue", icon: .plus, kind: .main, unavailable: unavailable, perform: perform)
    }

    private func queue() {
        Task {
            state = .working("queue")
            try? await Task.sleep(for: .seconds(1))
            state = .answered(.init(text: "queued"))
            try? await Task.sleep(for: RowBadge.duration)
            state = .idle
        }
    }

    private func row(
        _ song: SongRow.Song, _ actions: [RowAction], _ state: RowState = .idle, star: @escaping () -> Void = {}
    ) -> some View {
        VStack(spacing: 0) {
            SongRow(song: song, labels: labels, star: star, link: {}, actions: actions, state: state)
            RowLine()
        }
    }
}

#Preview("Light") { SongRowSamples().sample(.light) }
#Preview("Dark") { SongRowSamples().sample(.dark) }
#Preview("Largest text") { SongRowSamples().sample(.largest) }
#endif
