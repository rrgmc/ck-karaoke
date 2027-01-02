#if DEBUG
import SwiftUI

/// The tabs of a phone.
struct PhoneSample: View {
    var body: some View {
        TabView {
            tab("Songs", .search) { SongsSample() }
            tab("Now", .note) { NowSample() }
            tab("Queue", .queue) { QueueSample() }.badge(Text(verbatim: "4"))
            tab("Settings", .settings) { EmptyState(icon: .settings, message: "Settings") }
        }
        .tint(Color(.action))
        .banner(.init(text: "Queued: Paper Lanterns", level: .good))
    }

    private func tab(_ title: String, _ icon: ImageResource, @ViewBuilder content: () -> some View) -> some View {
        NavigationStack { content().navigationTitle(Text(verbatim: title)) }
            .tabItem { Label { Text(verbatim: title) } icon: { Image(icon) } }
    }
}

/// The sidebar and the player bar of an iPad and a Mac.
struct WideSample: View {
    @State private var shown = "Songs"
    @State private var showsPlayer = false

    var body: some View {
        SidebarFrame(
            entries: [
                .init(id: "Songs", title: "Songs", icon: .search),
                .init(id: "Artists", title: "Artists", icon: .person),
                .init(id: "Favorites", title: "Favorites", icon: .star),
                .init(id: "Now", title: "Now", icon: .note),
                .init(id: "Queue", title: "Queue", icon: .queue, count: 4),
                .init(id: "Settings", title: "Settings", icon: .settings),
            ], shown: $shown
        ) {
            NavigationStack { screen.navigationTitle(Text(verbatim: shown)) }
        } player: {
            PlayerBar(
                now: .init(
                    title: "Paper Lanterns", artist: "The Tin Sparrows", number: "#1001", position: "1:12"),
                open: shown == "Now" ? nil : { showsPlayer = true })
        }
        .sheet(isPresented: $showsPlayer) {
            SheetFrame(title: "Now Playing", close: { showsPlayer = false }) { NowSample() }
        }
    }

    @ViewBuilder private var screen: some View {
        switch shown {
        case "Songs": SongsSample()
        case "Artists": NamesSample(kind: .artist, names: ["Banda Maré Alta", "Copper Lake", "Nell Harrow"])
        case "Favorites": NamesSample(kind: .folder, names: ["Duets", "Friday", "Para cantar em dupla"])
        case "Now": NowSample()
        case "Queue": QueueSample()
        default: EmptyState(icon: .settings, message: shown)
        }
    }
}

private struct SongsSample: View {
    @Environment(\.hasSidebar) private var hasSidebar
    @State private var scroll = ListScroll()
    @State private var text = ""
    @State private var list = "songs"
    @State private var language: String?
    @State private var letter: String?
    @State private var showsExtras = false
    @State private var starred: Int?

    private let labels = SongRow.Labels(Words())
    private static let songs: [SongRow.Song] = [
        .init(title: "Cardboard Crown", artist: "Nell Harrow", number: "#90"),
        .init(title: "Glass Mountain", artist: "Copper Lake", number: "#88"),
        .init(title: "Harbor", artist: "Copper Lake", number: "#12", isFavorite: true),
        .init(title: "Kite Season", artist: "Nell Harrow", number: "#1204"),
        .init(title: "Maré Cheia", artist: "Banda Maré Alta", number: "#7"),
        .init(title: "Neon Orchard", artist: "The Tin Sparrows", number: "#1002"),
        .init(title: "Paper Lanterns", artist: "The Tin Sparrows", number: "#1001", isFavorite: true),
        .init(title: "Rua Sem Fim", artist: "Banda Maré Alta", number: "#2044"),
        .init(title: "Winter Ferry", artist: "Copper Lake", number: "#412"),
    ]

    var body: some View {
        FixedTop {
            VStack(alignment: .leading, spacing: 8) {
                if !hasSidebar {
                    SegmentedSwitch(
                        name: "List",
                        choices: [("songs", "Songs"), ("artists", "Artists"), ("favorites", "Favorites")],
                        choice: $list)
                }
                HStack(alignment: .top, spacing: 8) {
                    FlowLayout {
                        FilterMenu(
                            name: "Language", all: "All languages",
                            options: [.init(id: "0", title: "English (58)"), .init(id: "3", title: "Português (31)")],
                            choice: $language)
                        FilterMenu.letters(Words(), choice: $letter)
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    ExtraSwitch(label: "Show play-now controls", isOn: $showsExtras)
                }
            }
        } list: { top in
            LongList(count: Self.songs.count, scroll: scroll) {
                top
                Text(verbatim: "\(Self.songs.count) songs").font(.detail).foregroundStyle(Color(.textDim))
            } row: { row in
                SongRow(
                    song: Self.songs[row], labels: labels, star: { starred = row }, filing: filing(row), link: {},
                    actions: [RowAction(id: "queue", title: "Add to queue", icon: .plus, kind: .main)]
                        + (showsExtras ? Samples.songExtras : []),
                    state: row == 6 ? .answered(.init(text: "queued")) : .idle)
            } end: {
            }
        }
        .background(Color(.screen))
        .songSearch($text, prompt: "Song title or number")
    }

    private func filing(_ row: Int) -> RowPopover? {
        guard starred == row else { return nil }
        return RowPopover(isOpen: Binding { true } set: { if !$0 { starred = nil } }) {
            AnyView(
                FolderPicker(
                    title: Self.songs[row].title, artist: Self.songs[row].artist,
                    folders: [.init(id: 1, name: "Duets", holds: false, songs: 12)], toggle: { _ in starred = nil },
                    make: { _ in }, more: {}, close: { starred = nil }
                )
                .folderSheet())
        }
    }
}

private struct NamesSample: View {
    let kind: NameRow.Kind
    let names: [String]

    var body: some View {
        List {
            ForEach(names, id: \.self) { name in
                NavigationLink(value: name) {
                    NameRow(kind: kind, name: name, count: "12 songs").padding(.vertical, 4)
                }
            }
            .plainRows()
        }
        .plainList()
        .background(Color(.screen))
        .navigationDestination(for: String.self) { Text(verbatim: $0).navigationTitle($0) }
    }
}

private struct NowSample: View {
    var body: some View {
        ScrollView {
            PlayerCard(
                now: .init(
                    title: "Paper Lanterns", artist: "The Tin Sparrows", number: "#1001", position: "1:12",
                    lyrics: ["Paper lanterns on the water", "drifting slowly out of sight"]),
                mixer: .init(key: 2, tempo: 0, song: 91, mic: 66, echo: 25), star: Samples.star(isOn: true),
                act: { _ in true }
            )
            .padding(16)
            .frame(maxWidth: 560)
            .frame(maxWidth: .infinity)
        }
        .background(Color(.screen))
    }
}

private struct QueueSample: View {
    private let star = SongRow.Labels(Words()).star
    private static let entries: [QueueRow.Entry] = [
        .init(place: 1, title: "Harbor", artist: "Copper Lake", number: "#12", singer: "Ana"),
        .init(place: 2, title: "Rua Sem Fim", artist: "Banda Maré Alta", number: "#2044", singer: "Beto"),
        .init(place: 3, title: "Kite Season", artist: "Nell Harrow", number: "#1204"),
        .init(place: 4, title: "Neon Orchard", artist: "The Tin Sparrows", number: "#1002", singer: "Nina"),
    ]

    var body: some View {
        List {
            ForEach(Self.entries, id: \.place) { entry in
                let actions = Samples.queueActions(isFirst: entry.place == 1, isLast: entry.place == 4)
                QueueRow(entry: entry, star: star, openStar: {}, actions: actions)
                    .swipeRemoves(actions.last)
            }
            .plainRows()
        }
        .plainList()
        .background(Color(.screen))
    }
}
#endif
