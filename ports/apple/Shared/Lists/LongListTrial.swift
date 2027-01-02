#if CK_TRIAL
import Observation
import SwiftUI

/// A song list as long as the unit's, with invented songs. **It is for measuring how the list scrolls on a device
/// while the Go core is not there**, so a Release build of the trial app has it. `Launch` says how to open it.
///
/// It stands in the real layout, with the sidebar and the player bar on an iPad.
struct LongListTrial: View {
    @State private var model: LongListModel
    private let start: Int?

    /// - Parameter page: how many songs to read at a time, or none for all of them at once.
    init(songs: Int, page: Int?, row: Int?) {
        _model = State(initialValue: LongListModel(songs: songs, page: page, row: row))
        start = row
    }

    var body: some View {
        ByRoom {
            SidebarFrame(
                entries: [
                    .init(id: 0, title: "Songs", icon: .search), .init(id: 1, title: "Queue", icon: .queue, count: 4),
                ], shown: .constant(0)
            ) {
                NavigationStack { list }
            } player: {
                PlayerBar(now: .init(title: "Paper Lanterns", artist: "The Tin Sparrows", position: "1:12"), open: {})
            }
        } narrow: {
            NavigationStack { list }
        }
    }

    private var list: some View {
        LongListScreen(model: model, start: start)
            .navigationTitle(Text(verbatim: "Songs"))
            #if os(iOS)
            .navigationBarTitleDisplayMode(.inline)
            #endif
    }
}

/// The songs, what was pressed on them, and the place of the list.
@MainActor @Observable
final class LongListModel {
    let scroll = ListScroll()
    private(set) var count: Int
    private(set) var favorites: Set<Int> = []
    private(set) var states: [Int: RowState] = [:]

    private let songs: Int
    private let page: Int?

    init(songs: Int, page: Int?, row: Int?) {
        self.songs = songs
        self.page = page
        count = page.map { min(max($0, (row ?? 0) + $0), songs) } ?? songs
    }

    var hasMore: Bool { count < songs }

    func more() {
        if let page, hasMore { count = min(count + page, songs) }
    }

    func star(_ row: Int) { favorites.formSymmetricDifference([row]) }

    func queue(_ row: Int) {
        Task {
            states[row] = .working("queue")
            try? await Task.sleep(for: .milliseconds(500))
            states[row] = .answered(.init(text: "queued"))
            try? await Task.sleep(for: RowBadge.duration)
            states[row] = nil
        }
    }

    func song(_ row: Int) -> SongRow.Song {
        let (title, artist) = InventedSongs.song(row)
        return .init(title: title, artist: artist, number: "#\(row + 1)", isFavorite: favorites.contains(row))
    }
}

struct LongListScreen: View {
    let model: LongListModel
    let start: Int?

    @State private var text = ""
    @State private var showsExtras = false
    /// Read once for all rows.
    private let labels = SongRow.Labels(Words())

    var body: some View {
        FixedTop {
            HStack {
                FilterMenu.letters(Words(), choice: .constant(nil))
                Spacer()
                ExtraSwitch(label: "Show play-now controls", isOn: $showsExtras)
            }
        } list: { top in
            LongList(count: model.count, scroll: model.scroll, start: start, nearTheEnd: model.more) {
                top
                Text(verbatim: "\(model.count) songs").font(.detail).foregroundStyle(Color(.textDim))
            } row: { row in
                SongRow(
                    song: model.song(row), labels: labels, star: { model.star(row) }, link: {}, actions: actions(row),
                    state: model.states[row] ?? .idle)
            } end: {
                if model.hasMore { ProgressView().frame(maxWidth: .infinity, minHeight: touchTarget) }
            }
            .accessibilityIdentifier("long-list")
            .onChange(of: top == nil) { model.scroll.hold() }
        }
        .background(Color(.screen))
        .songSearch($text, prompt: "Song title or number")
    }

    private func actions(_ row: Int) -> [RowAction] {
        let add = RowAction(id: "queue", title: "Add to queue", icon: .plus, kind: .main) { model.queue(row) }
        guard showsExtras else { return [add] }
        return [
            add, RowAction(id: "next", title: "Play next", icon: .up),
            RowAction(id: "play", title: "Play now", icon: .play),
        ]
    }
}

/// Titles and artists that nobody recorded, always the same for the same row. Some take two lines on a phone.
enum InventedSongs {
    static func song(_ row: Int) -> (title: String, artist: String) {
        let first = firsts[row % firsts.count]
        let second = seconds[row / firsts.count % seconds.count]
        let ending = row % 7 == 3 ? " (A Very Long Evening Beside the Quiet Harbor Wall)" : ""
        return ("\(first) \(second) \(row + 1)\(ending)", artists[row % artists.count])
    }

    private static let firsts = [
        "Amber", "Broken", "Candle", "Distant", "Empty", "Faded", "Garden", "Hollow", "Inland", "Jasmine", "Kinder",
        "Lantern", "Marble", "Northern", "Orchard", "Painted", "Quiet", "Ribbon", "Silver", "Tidal", "Umber",
        "Velvet", "Winter",
    ]
    private static let seconds = [
        "Avenue", "Balcony", "Carousel", "Daybreak", "Estação", "Ferry", "Gramado", "Horizon", "Island", "Janela",
        "Kite", "Ladder", "Maré", "Nevoeiro", "Orbit", "Parade", "Quintal", "River", "Saudade",
    ]
    private static let artists = [
        "The Tin Sparrows", "Banda Maré Alta", "Copper Lake", "Nell Harrow",
        "Orquestra Popular dos Amigos do Bairro de Cima",
    ]
}
#endif
