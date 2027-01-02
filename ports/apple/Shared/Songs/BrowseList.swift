import CKCore
import Observation

/// One list of songs, artists or folders: its question, the rows read so far, and the row at the top.
///
/// **A newer question always wins.** One is out at a time. When its answer comes and the filters have changed since,
/// the answer is dropped and the newest question is asked. So a list never shows an older answer over a newer one,
/// and a fast typist never builds up a line of questions.
@MainActor @Observable
final class BrowseList {
    /// How many rows are read at a time.
    static let page = 50

    /// What the list holds, and what narrows it. Its first row and how many are not in it.
    private(set) var request: BrowseRequest

    private(set) var songs: [Song] = []
    private(set) var artists: [Artist] = []
    private(set) var folders: [Folder] = []
    /// The newest answer, for what stands around the rows: the filters to choose from, the count and the empty text.
    private(set) var answer: Browse?
    /// Why the last question failed. The rows read before it are still there.
    private(set) var failure: String?
    /// The row to go to as soon as the rows are read.
    private(set) var goal: Int?
    /// Where the list stands on the screen. No view draws itself again because of it.
    let scroll = ListScroll()

    /// Reads one part of the list.
    @ObservationIgnored private let read: @MainActor (BrowseRequest) async throws -> Browse
    /// Counts the questions, so that an answer knows whether it is still wanted.
    @ObservationIgnored private var turn = 0
    /// How many rows the question that waits wants.
    @ObservationIgnored private var wanted: Int?
    @ObservationIgnored private var reading: Task<Void, Never>?
    @ObservationIgnored private var isReadingOn = false

    init(_ request: BrowseRequest, read: @escaping @MainActor (BrowseRequest) async throws -> Browse) {
        self.request = request
        self.read = read
    }

    /// How many rows are read.
    var count: Int { songs.count + artists.count + folders.count }

    /// The row to return to.
    var row: Int { max(goal ?? scroll.top, 0) }

    // MARK: Changing the list

    /// Asks another question, and shows its answer from the top.
    func narrow(_ change: (inout BrowseRequest) -> Void) {
        var changed = request
        change(&changed)
        guard changed != request else { return }
        request = changed
        goal = nil
        scroll.goToTheTop()
        ask(rows: Self.page)
    }

    /// Reads the first rows, if nothing was asked yet.
    func start() {
        if answer == nil && reading == nil { ask(rows: Self.page) }
    }

    /// Reads the rows again that are there now, because what they say changed.
    func readAgain() {
        if answer != nil || reading != nil { ask(rows: max(count, Self.page)) }
    }

    /// Goes back to where somebody was. The rows down to it are read at once, and a page after them.
    func restore(_ request: BrowseRequest, row: Int) {
        self.request = request
        // The first row is the top of the list, with everything above it.
        goal = row > 0 ? row : nil
        ask(rows: row + Self.page)
    }

    /// The list stands at the place that somebody returned to.
    func arrived() { goal = nil }

    // MARK: Reading

    /// Waits until no question is out. For a test.
    func settled() async { await reading?.value }

    private func ask(rows: Int) {
        turn += 1
        wanted = rows
        if reading == nil { reading = Task { await answerTheNewest() } }
    }

    private func answerTheNewest() async {
        while let rows = wanted {
            wanted = nil
            let mine = turn
            var question = request
            question.limit = rows
            do {
                let answer = try await read(question)
                guard mine == turn else { continue }
                songs = []
                artists = []
                folders = []
                take(answer)
                if scroll.top >= count { scroll.goToTheTop() }
                if let row = goal, row >= count { goal = nil }
            } catch {
                if mine == turn { failure = AppModel.sentence(of: error) }
            }
        }
        reading = nil
    }

    /// Reads the next page, when the rows near the end appear.
    func more() {
        guard let answer, answer.hasMore, !isReadingOn, reading == nil else { return }
        isReadingOn = true
        let mine = turn
        var question = request
        question.offset = answer.nextOffset
        question.limit = Self.page
        Task {
            defer { isReadingOn = false }
            do {
                let answer = try await read(question)
                if mine == turn { take(answer) }
            } catch {
                if mine == turn { failure = AppModel.sentence(of: error) }
            }
        }
    }

    private func take(_ answer: Browse) {
        failure = nil
        self.answer = answer
        songs += answer.songs
        artists += answer.artists
        folders += answer.folders
    }
}
