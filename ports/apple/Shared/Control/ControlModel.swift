import CKCore
import Observation

/// The song that plays and the queue, as the machine last told them, and the presses on songs and on the queue.
/// `AppModel` sets the first two, and its `gap` says when they no longer hold.
@MainActor @Observable
final class ControlModel {
    var now = Now()

    /// The queue. **It stands still while a song moves**: a unit takes songs out and adds them back, and tells each
    /// step.
    var queue: QueueList {
        get { shown }
        set { hear(newValue) }
    }
    private var shown = QueueList()

    /// The presses on the songs of every list, by the number of the song.
    let songs: RowPresses<Int>
    /// The presses on the queue, by the ID of the entry.
    let entries: RowPresses<String>

    /// A move under way.
    private struct Move {
        let entry: String
        /// The IDs in the order that it leads to, once the machine has done it.
        var expected: [String]?
        /// What the machine told since it began.
        var told: QueueList?
    }
    @ObservationIgnored private var move: Move?
    /// How long a queue may take to show a move that is done.
    @ObservationIgnored private let settling: Duration
    @ObservationIgnored private var late: Task<Void, Never>?
    @ObservationIgnored private var isChanging = false

    init(
        songs: RowPresses<Int> = RowPresses(), entries: RowPresses<String> = RowPresses(),
        settling: Duration = .seconds(5)
    ) {
        self.songs = songs
        self.entries = entries
        self.settling = settling
    }

    // MARK: The queue

    /// Moves or removes an entry. `work` asks the machine, and answers whether it did it. One change goes on at a
    /// time, because the unit has no moves of its own, and two at once would mix their songs.
    ///
    /// - Parameter removed: the answer on the row of a song that was removed. The row goes with the next queue.
    @discardableResult
    func change(
        _ action: EntryAction, _ entry: QueuedSong, removed: String, _ work: @escaping @MainActor () async -> Bool
    ) -> Task<Void, Never>? {
        guard !isChanging else { return nil }
        isChanging = true
        let press = entries.run(action.rawValue, on: entry.entryID) { [self] in
            defer { isChanging = false }
            if action == .remove {
                return await work() ? RowBadge.Answer(text: removed, level: .plain) : nil
            }
            // A move before this one may still wait for its queue.
            late?.cancel()
            move = Move(entry: entry.entryID)
            if await work() { done(by: action == .up ? -1 : 1) } else { release() }
            return nil
        }
        // The row still works on the press before, so this one did not begin.
        if press == nil { isChanging = false }
        return press
    }

    private func hear(_ queue: QueueList) {
        guard move != nil else {
            shown = queue
            return
        }
        move?.told = queue
        if isSettled { release() }
    }

    /// The machine moved the entry. This shows the new order before the machine tells it.
    private func done(by offset: Int) {
        guard let entry = move?.entry, let from = shown.entries.firstIndex(where: { $0.entryID == entry }) else {
            return release()
        }
        let to = min(max(from + offset, 0), shown.entries.count - 1)
        var queue = shown
        queue.entries.swapAt(from, to)
        queue.entries[from].position = shown.entries[from].position
        queue.entries[to].position = shown.entries[to].position
        shown = queue
        move?.expected = queue.entries.map(\.entryID)
        if isSettled { return release() }
        late = Task {
            if (try? await Task.sleep(for: settling)) != nil { release() }
        }
    }

    /// Whether the machine tells the queue with the entry back in it, in the order that the move leads to. Other
    /// songs may have come or gone.
    private var isSettled: Bool {
        guard let move, let expected = move.expected, let told = move.told?.entries.map(\.entryID) else { return false }
        return told.contains(move.entry) && told.filter(expected.contains) == expected.filter(told.contains)
    }

    private func release() {
        late?.cancel()
        late = nil
        if let told = move?.told { shown = told }
        move = nil
    }

    // MARK: The player

    /// What the player shows.
    func playing(_ words: Words) -> NowPlaying {
        guard now.hasSong else {
            return NowPlaying(
                title: words("Nothing playing"),
                hint: now.next.isEmpty ? words("Queue a song to start") : words("Up next: %s", now.next))
        }
        return NowPlaying(
            title: now.title, artist: now.artist, number: now.songID.isEmpty ? "" : "#\(now.songID)",
            position: now.position.isEmpty ? nil : now.position, lyrics: now.lyrics)
    }

    /// The mixer, or none for a machine that offers none.
    var mixer: PlayerCard.Mixer? {
        guard !now.caps.noMixer else { return nil }
        func known(_ level: Int) -> Int? { now.online && level >= 0 ? level : nil }
        return PlayerCard.Mixer(
            key: now.key, tempo: now.tempo, song: known(now.volume), mic: known(now.mic), echo: known(now.echo))
    }
}
