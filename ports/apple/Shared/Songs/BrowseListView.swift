import CKCore
import SwiftUI

/// The rows of one list, and what narrows them above it. The top stays while the rows scroll, and the list reads on
/// by itself. `LongList` says what keeps it fast.
struct BrowseListView<Header: View>: View {
    let list: BrowseList
    /// What stands above the filters, such as the way to another list.
    @ViewBuilder let header: Header

    @Environment(AppModel.self) private var app

    var body: some View {
        FixedTop {
            VStack(alignment: .leading, spacing: 8) {
                header
                ListFilters(list: list)
            }
        } list: { top in
            rows(top)
                // A top that joins the list is one more thing in it.
                .onChange(of: top == nil) { list.scroll.hold() }
        }
        .background(Color(.screen))
        .songSearch(text, prompt: list.answer?.placeholder ?? "")
    }

    private func rows(_ top: MeasuredTop<some View>?) -> some View {
        // Once for all rows.
        let labels = SongRow.Labels(app.words)
        return LongList(
            count: list.count, scroll: list.scroll, start: list.goal, arrived: list.arrived, nearTheEnd: list.more
        ) {
            top
            around
        } row: { row in
            if list.songs.indices.contains(row) {
                SongLine(song: list.songs[row], list: list, app: app, labels: labels)
            } else if list.artists.indices.contains(row) {
                ArtistLine(artist: list.artists[row])
            }
        } end: {
            end
        }
        .accessibilityIdentifier("song-list")
    }

    /// The count, or why there is nothing.
    @ViewBuilder private var around: some View {
        if let answer = list.answer {
            if list.count > 0 {
                Text(verbatim: answer.countText)
                    .font(.detail)
                    .foregroundStyle(Color(.textDim))
                    .accessibilityIdentifier("list-count")
            } else if list.failure == nil {
                EmptyState(icon: .search, message: answer.emptyText)
            }
        }
    }

    @ViewBuilder private var end: some View {
        if let failure = list.failure {
            EmptyState(
                icon: .alert, message: failure,
                offer: .init(title: app.words("Try again")) { if list.count > 0 { list.more() } else { list.readAgain() } },
                tint: Color(.alert))
        } else if list.answer?.hasMore == true {
            ProgressView().frame(maxWidth: .infinity, minHeight: touchTarget)
        }
    }

    private var text: Binding<String> {
        Binding { list.request.text } set: { text in app.screens.songs.narrow(list) { $0.text = text } }
    }
}

/// The language and the first letter, each only where the list offers it.
struct ListFilters: View {
    let list: BrowseList

    @Environment(AppModel.self) private var app

    var body: some View {
        if let answer = list.answer {
            HStack(alignment: .top, spacing: 8) {
                FlowLayout {
                    if answer.languageFilter, !answer.languages.isEmpty {
                        FilterMenu(
                            name: app.words("Language"), all: app.words("All languages"),
                            options: answer.languages.map { .init(id: "\($0.id)", title: "\($0.name) (\($0.songs))") },
                            choice: language)
                    }
                    if answer.letterFilter { FilterMenu.letters(app.words, choice: letter) }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                extras
            }
        }
    }

    private var language: Binding<String?> {
        Binding {
            list.request.languageID == 0 ? nil : "\(list.request.languageID)"
        } set: { choice in
            app.screens.songs.narrow(list) { $0.languageID = choice.flatMap(Int.init) ?? 0 }
        }
    }

    private var letter: Binding<String?> {
        Binding {
            list.request.letter.isEmpty ? nil : list.request.letter
        } set: { choice in
            app.screens.songs.narrow(list) { $0.letter = choice ?? "" }
        }
    }
}
