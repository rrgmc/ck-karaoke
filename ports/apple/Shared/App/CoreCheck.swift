#if CK_TRIAL
import CKCore
import Observation
import SwiftUI

/// Runs the Go core step by step on a device, with the time of each step, and then shows its songs. **It is for the
/// trial**, so Release builds have it until the apps have screens. `Launch` says how to open it.
///
/// The steps also go to the app's output.
struct CoreCheck: View {
    /// Where the songs come from.
    enum Source: Equatable {
        /// The machine on the network, with the app's real data folder.
        case machine
        /// The demo, which needs no network.
        case demo
        /// A song list file in the app's data folder, which is copied and not touched.
        case file(String)
    }

    @State private var model: CoreCheckModel

    init(source: Source, isOnlyTheList: Bool) {
        _model = State(initialValue: CoreCheckModel(source: source, isOnlyTheList: isOnlyTheList))
    }

    var body: some View {
        NavigationStack {
            content
                .background(Color(.screen))
                .navigationTitle(Text(verbatim: "Core check"))
                #if os(iOS)
                .navigationBarTitleDisplayMode(.inline)
                #endif
        }
        .task { await model.run() }
    }

    @ViewBuilder private var content: some View {
        if let songs = model.songs {
            CoreSongList(songs: songs) { steps }
        } else {
            ScrollView { steps.frame(maxWidth: .infinity, alignment: .leading).padding() }
        }
    }

    private var steps: some View {
        Text(verbatim: model.lines.joined(separator: "\n"))
            .font(.body.monospacedDigit())
            .foregroundStyle(Color(.text))
            .textSelection(.enabled)
            .accessibilityIdentifier("core-check")
    }
}

/// The songs of the core in the long list.
private struct CoreSongList<Top: View>: View {
    let songs: CoreSongs
    @ViewBuilder let top: Top

    /// Read once for all rows.
    private let labels = SongRow.Labels(Words())

    var body: some View {
        LongList(count: songs.rows.count, scroll: songs.scroll, nearTheEnd: songs.more) {
            top
            Text(verbatim: songs.countText).font(.detail).foregroundStyle(Color(.textDim))
        } row: { row in
            SongRow(song: songs.rows[row], labels: labels, star: {}, link: {}, actions: Self.actions)
        } end: {
            if songs.hasMore { ProgressView().frame(maxWidth: .infinity, minHeight: touchTarget) }
        }
        .accessibilityIdentifier("long-list")
    }

    private static var actions: [RowAction] { [RowAction(id: "queue", title: "Add to queue", icon: .plus, kind: .main)] }
}

/// The songs that were read so far. `more` reads the next ones.
@MainActor @Observable
private final class CoreSongs {
    let scroll = ListScroll()
    private(set) var rows: [SongRow.Song]
    private(set) var hasMore: Bool
    let countText: String

    private let session: Session
    @ObservationIgnored private var next: Int
    @ObservationIgnored private var isReading = false

    init(session: Session, first: Browse) {
        self.session = session
        rows = first.songs.map(SongRow.Song.init)
        hasMore = first.hasMore
        next = first.nextOffset
        countText = first.countText
    }

    func more() {
        guard hasMore, !isReading else { return }
        isReading = true
        Task {
            defer { isReading = false }
            guard let page = try? await session.browse(request: BrowseRequest(mode: .songs, offset: next)) else { return }
            rows += page.songs.map(SongRow.Song.init)
            next = page.nextOffset
            hasMore = page.hasMore
        }
    }
}

extension SongRow.Song {
    fileprivate init(_ song: CKCore.Song) {
        self.init(title: song.title, artist: song.artist, number: "#\(song.id)", isFavorite: song.favorite)
    }
}

@MainActor @Observable
private final class CoreCheckModel {
    private(set) var lines: [String] = []
    private(set) var songs: CoreSongs?

    private let source: CoreCheck.Source
    private let isOnlyTheList: Bool
    @ObservationIgnored private let started = ContinuousClock.now

    private struct Failure: Error { let text: String }

    init(source: CoreCheck.Source, isOnlyTheList: Bool) {
        self.source = source
        self.isOnlyTheList = isOnlyTheList
    }

    func run() async {
        do {
            if !isOnlyTheList { try await check() }
            let session = try await step("opened for the list") { (try await self.open(), "") }
            try await wait(session, "song list ready", seconds: 30) { self.list($0) }
            let first = try await session.browse(request: BrowseRequest(mode: .songs))
            songs = CoreSongs(session: session, first: first)
        } catch let error as SessionError {
            say("FAILED: \(error.code.rawValue): \(error.said)")
        } catch let error as Failure {
            say("FAILED: \(error.text)")
        } catch {
            say("FAILED: \(error)")
        }
    }

    private func check() async throws {
        let session = try await step("opened") { (try await self.open(), "") }
        try await wait(session, source == .machine ? "unit found" : "connected", seconds: 120) { self.online($0) }
        try await wait(session, "song list ready", seconds: 600) { self.list($0) }
        try await step("first page read") {
            let page = try await session.browse(request: BrowseRequest(mode: .songs))
            return ((), "\(page.songs.count) of \(page.total) songs")
        }
        try await step("queue read") { ((), "\(try await session.queue().total) songs") }
        try await step("suspended") {
            session.suspend()
            try await session.waitSuspended()
            return ((), "")
        }
        session.resume()
        try await wait(session, "resumed", seconds: 60) { self.online($0) }
        try await step("closed") {
            await session.close()
            return ((), "")
        }
    }

    /// Opens the session. Only the real one searches the network: the other ones have an address of this device,
    /// where nothing answers, and a folder of their own. It starts empty, because a session takes a song list from a
    /// file only while it has none.
    private func open() async throws -> Session {
        let isReal = source == .machine
        let folder = isReal ? DataFolder.standard : URL.cachesDirectory.appending(path: "core-check")
        if !isReal { try? FileManager.default.removeItem(at: folder) }
        let session = try await Session.open(
            .thisDevice(
                backend: AppVariant.current == .queueRemote && isReal ? .queue : .unit, folder: folder,
                address: isReal ? "" : "127.0.0.1:9"))
        switch source {
        case .machine: break
        case .demo: try await session.startDemo()
        case .file(let name):
            _ = try await session.importSongs(
                path: DataFolder.standard.appending(path: name).path(percentEncoded: false))
        }
        return session
    }

    private nonisolated func online(_ update: Update) -> String? {
        if case .connection(let now) = update, now.online { "" } else { nil }
    }

    private nonisolated func list(_ update: Update) -> String? {
        guard case .songList(let list) = update, list.ready else { return nil }
        return "\(list.songs) songs"
    }

    /// Reads the updates until one has an answer.
    private func wait(
        _ session: Session, _ name: String, seconds: Int, for answer: @escaping @Sendable (Update) -> String?
    ) async throws {
        try await step(name) {
            try await withThrowingTaskGroup(of: String?.self) { group in
                group.addTask {
                    for await update in session.updates { if let answer = answer(update) { return answer } }
                    return nil
                }
                group.addTask {
                    try await Task.sleep(for: .seconds(seconds))
                    return nil
                }
                defer { group.cancelAll() }
                guard let answer = try await group.next() ?? nil else { throw Failure(text: "\(name): not in time") }
                return ((), answer)
            }
        }
    }

    @discardableResult
    private func step<Value: Sendable>(_ name: String, _ work: () async throws -> (Value, String)) async throws -> Value {
        let start = ContinuousClock.now
        let (value, detail) = try await work()
        let took = (ContinuousClock.now - start).formatted(.units(allowed: [.milliseconds], width: .narrow))
        say("\(name): \(took)\(detail.isEmpty ? "" : ", \(detail)")")
        return value
    }

    private func say(_ line: String) {
        let at = (ContinuousClock.now - started).formatted(
            .units(allowed: [.seconds], width: .narrow, fractionalPart: .show(length: 2)))
        lines.append("\(at)  \(line)")
        print("core check: \(lines.last ?? "")")
    }
}
#endif
