import CKCore
import SwiftUI

/// The songs that wait, with the buttons that move and remove them.
struct QueueScreen: View {
    @Environment(AppModel.self) private var app
    /// The song that somebody wants to remove, until they are sure.
    @State private var removing: QueuedSong?

    var body: some View {
        NavigationStack {
            content
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .background(Color(.screen))
                .navigationTitle(Text(verbatim: AppScreen.queue.title(app.words)))
                .phoneTitle(isLarge: false)
        }
        // The machine tells each change by itself. This is for one that it did not tell.
        .task { await app.readQueue() }
        .alert(question, isPresented: isAsking, presenting: removing) { entry in
            Button(app.words("Remove from queue"), role: .destructive) { app.change(.remove, entry) }
            Button(app.words("Cancel"), role: .cancel) {}
        }
    }

    private var question: String { app.words("Remove “%s” from the queue?", removing?.name ?? "") }

    private var isAsking: Binding<Bool> {
        Binding { removing != nil } set: { if !$0 { removing = nil } }
    }

    @ViewBuilder private var content: some View {
        let queue = app.control.queue
        switch app.gap {
        case .trying(let text)?: LoadingState(message: text)
        case .lost(let reason, _)?: EmptyState(icon: .alert, message: reason, tint: Color(.alert))
        case nil:
            if queue.pending {
                LoadingState(message: app.words("Loading the queue…"))
            } else {
                list(queue)
            }
        }
    }

    private func list(_ queue: QueueList) -> some View {
        let star = SongRow.Labels(app.words).star
        return List {
            Group {
                if queue.entries.isEmpty {
                    EmptyState(icon: .queue, message: app.words("The queue is empty.")).listRowSeparator(.hidden)
                } else {
                    Text(verbatim: queue.countText)
                        .font(.detail)
                        .foregroundStyle(Color(.textDim))
                        .padding(.vertical, 8)
                        .listRowSeparator(.hidden)
                        .accessibilityIdentifier("queue-count")
                    ForEach(queue.entries, id: \.entryID) { row($0, of: queue, star: star) }
                }
            }
            .plainRows()
        }
        .plainList()
        .refreshable { await app.readQueue() }
        .accessibilityIdentifier("queue-list")
    }

    private func row(_ entry: QueuedSong, of queue: QueueList, star: StarButton.Labels) -> some View {
        let actions = queue.caps.entryIds ? actions(entry, of: queue) : []
        let state = app.control.entries.state(of: entry.entryID)
        return QueueRow(entry: QueueRow.Entry(entry), star: star, actions: actions, state: state)
            .swipeRemoves(state == .idle ? actions.last : nil)
    }

    /// *Remove* is the last of them.
    private func actions(_ entry: QueuedSong, of queue: QueueList) -> [RowAction] {
        let words = app.words
        // A move takes seconds on a unit, and nothing else can change the queue until it is done.
        let working = app.control.entries.working
        let isFree = working == nil || working == entry.entryID
        return [
            RowAction(
                id: EntryAction.up.rawValue, title: words("Move up"), icon: .up, isEnabled: isFree && entry.position > 1
            ) { app.change(.up, entry) },
            RowAction(
                id: EntryAction.down.rawValue, title: words("Move down"), icon: .down,
                isEnabled: isFree && entry.position < queue.total
            ) { app.change(.down, entry) },
            RowAction(
                id: EntryAction.remove.rawValue, title: words("Remove from queue"), icon: .close, kind: .destructive,
                isEnabled: isFree
            ) { removing = entry },
        ]
    }
}

extension QueueRow.Entry {
    init(_ entry: QueuedSong) {
        self.init(
            place: entry.position, title: entry.name, artist: entry.artist, number: "#\(entry.songID)",
            singer: entry.by, isFavorite: entry.favorite)
    }
}

extension AppModel {
    func change(_ action: EntryAction, _ entry: QueuedSong) {
        control.change(action, entry, removed: words("removed")) { [self] in
            await ask { try await $0.entryAction(action: action, entryID: entry.entryID) } != nil
        }
    }

    /// Asks the machine for its queue again. The answer comes as an update.
    func readQueue() async {
        // Not `ask`: the list that is there stays, and a machine that is away has its own sentence.
        _ = try? await session?.queue()
    }
}
