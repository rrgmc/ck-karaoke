import CKCore
import Foundation
import Observation

/// Everything that the screens read. It holds the one session, and turns each of its updates into state on the main
/// actor.
///
/// **There is one, and every screen reads it** from the environment. A screen that appears asks for nothing that is
/// here. What one screen alone shows, such as a page of songs, is in a model of its own in `screens`, which reads it
/// through `ask`.
@MainActor @Observable
final class AppModel {
    enum Phase: Equatable {
        case opening
        /// The session did not open, and why.
        case failed(String)
        case open
    }

    /// How long things wait. A test makes them short.
    struct Waits {
        /// Before a machine that does not answer is worth a word. An app that comes back to the front is offline
        /// for about a second.
        var away = Duration.seconds(5)
        /// After the last change of a list, before its place is kept. Somebody may still be typing.
        var place = Duration.milliseconds(400)
    }

    private(set) var phase = Phase.opening
    private(set) var session: Session?
    private(set) var words: Words

    // What the session tells, each the newest.
    private(set) var app = AppState()
    private(set) var connection = Connection()
    private(set) var preferences = Preferences()
    /// None until the session told it.
    private(set) var songList: SongList?
    /// The song that plays and the queue.
    let control = ControlModel()

    /// The models of the screens. They end with the song list that they show: the demo has one of its own.
    private(set) var screens = ScreenModels()
    /// What just happened, in a sentence.
    let notices = Notices()

    /// The screen in front.
    var screen = AppScreen.songs {
        didSet {
            guard screen != oldValue else { return }
            if screen.isList { list = screen }
            session?.screenOpened()
        }
    }
    /// The list that the *Songs* tab of a phone goes back to.
    private(set) var list = AppScreen.songs

    /// Whether the system refuses this app the local network.
    private(set) var isNetworkDenied = false
    /// Whether the machine has answered since it was chosen.
    private var hasAnswered = false
    /// Whether the machine has been away for long enough to say so.
    private var isAway = false

    let waits: Waits
    private let opening: @MainActor () async throws -> Session
    /// None in an app that may not use the network, such as in a test.
    private let network: LocalNetwork?
    @ObservationIgnored private var isOpening = false
    @ObservationIgnored private var following: Task<Void, Never>?
    @ObservationIgnored private var overdue: Task<Void, Never>?

    /// - Parameter opening: opens the session. It is asked again after it failed.
    init(
        languages: [String] = Locale.preferredLanguages, waits: Waits = Waits(), network: LocalNetwork? = nil,
        opening: @escaping @MainActor () async throws -> Session
    ) {
        words = Words(Session.wordsFor(languages: languages).words)
        self.waits = waits
        self.network = network
        self.opening = opening
    }

    // MARK: The session

    /// Opens the session and follows it. The screens are there before any machine is found.
    func open() async {
        guard phase != .open, !isOpening else { return }
        isOpening = true
        defer { isOpening = false }
        phase = .opening
        do {
            let session = try await opening()
            words = Words(session.words().words)
            hear(.preferences(session.preferences()))
            hear(.app(try await session.app()))
            hear(.connection(try await session.connection()))
            hear(.songList(try await session.songList()))
            self.session = session
            phase = .open
            // The one loop over the updates, as long as the app runs.
            following = Task { [weak self] in
                for await update in session.updates { self?.hear(update) }
            }
        } catch {
            phase = .failed(Self.sentence(of: error))
        }
    }

    /// Takes in what the session tells. A test calls it in place of a session.
    func hear(_ update: Update) {
        switch update {
        case .app(let app):
            let isAnother = app.demo != self.app.demo
            self.app = app
            if isAnother { machineChanged() }
        case .connection(let connection):
            self.connection = connection
            connectionChanged()
        case .preferences(let preferences):
            let spoke = self.preferences.speaks
            self.preferences = preferences
            if let session, preferences.speaks != spoke {
                words = Words(session.words().words)
                screens.readAgain()
            }
        case .songList(let list):
            let isAnother = list.demo != songList?.demo || list.ready != songList?.ready
            songList = list
            if isAnother {
                screens = ScreenModels()
                screen = .songs
            }
        // A machine that is away tells nothing true. `gap` says so, after a moment in which both stay.
        case .now(let now): if now.online { control.now = now }
        case .queue(let queue): if !queue.offline { control.queue = queue }
        case .notice(let said):
            // The first start shows the connection in its place.
            if songList?.ready != false { say(said) }
        // No screen shows these.
        case .mySongs, .evening, .access, .updateNotice, .unknown: break
        }
    }

    #if DEBUG
    /// Shows what a session would tell, without one: for a test, and for a picture of a state that needs a machine.
    func stage(_ updates: [Update]) {
        phase = .open
        updates.forEach(hear)
    }
    #endif

    /// The app leaves the screen. **No connection stays open**: a unit serves two clients at most.
    func leave() {
        session?.suspend()
        overdue?.cancel()
        overdue = nil
    }

    /// Keeps the place in each list, for an app that is opened anew.
    func keepPlaces() async {
        await screens.songs.keepPlace(self)
    }

    /// Does what has to be done before the system may freeze the app. Call `leave` first.
    func finishLeaving() async {
        await keepPlaces()
        try? await session?.waitSuspended()
    }

    /// The app is in front again. What was said about the connection is as old as the moment it left.
    func comeBack() {
        overdue?.cancel()
        overdue = nil
        isAway = false
        session?.resume()
        connectionChanged()
    }

    // MARK: Asking

    /// Asks the session for something, and shows the sentence when it fails.
    @discardableResult
    func ask<Answer: Sendable>(_ work: @MainActor (Session) async throws -> Answer) async -> Answer? {
        guard let session else { return nil }
        do {
            return try await work(session)
        } catch {
            say(Said(tone: .bad, text: Self.sentence(of: error)))
            return nil
        }
    }

    /// Does something, and answers with the sentence when it fails, for a screen that shows it in its place.
    func attempt(_ work: @MainActor (Session) async throws -> Void) async -> String? {
        guard let session else { return nil }
        do {
            try await work(session)
            return nil
        } catch {
            return Self.sentence(of: error)
        }
    }

    /// Every failure of the session has a sentence of its own.
    static func sentence(of error: any Error) -> String {
        (error as? SessionError)?.said ?? error.localizedDescription
    }

    /// Shows a sentence for a moment. A newer one takes its place.
    func say(_ said: Said) { notices.say(Notice(said)) }

    /// Stays with the machine at an address, or searches for one again with an empty one. It answers with a sentence
    /// when that is no address.
    func connect(to address: String) async -> String? {
        let problem = await attempt { try await $0.connect(address: address) }
        if problem == nil {
            machineChanged()
            connectionChanged()
        }
        return problem
    }

    // MARK: The connection

    /// What is said while no machine answers. There is none while one does, and in the first moments after it was
    /// lost.
    var gap: PlayerGap? {
        if connection.online { return nil }
        if isNetworkDenied {
            return .lost(reason: words("This app is not allowed to use the local network."), detail: nil)
        }
        // A search that found nothing yet has lost nothing.
        if connection.reason == .searching || connection.reason == .searchingQueue { return .trying(connection.said) }
        if isAway { return .lost(reason: connection.said, detail: nil) }
        return hasAnswered ? nil : .trying(connection.said)
    }

    /// Whether `gap` is worth a mark beside the name of a screen.
    var isLost: Bool { if case .lost = gap { true } else { false } }

    private func connectionChanged() {
        if connection.online {
            machineChanged()
            hasAnswered = true
            isNetworkDenied = false
            network?.stop()
            return
        }
        if !app.demo { network?.watch { [weak self] in self?.networkIs(denied: $0) } }
        guard overdue == nil, !isAway else { return }
        overdue = Task { [weak self, wait = waits.away] in
            try? await Task.sleep(for: wait)
            if !Task.isCancelled { self?.isAway = true }
        }
    }

    /// Another machine starts with nothing to report.
    private func machineChanged() {
        overdue?.cancel()
        overdue = nil
        isAway = false
        hasAnswered = false
    }

    func networkIs(denied: Bool) {
        guard isNetworkDenied != denied else { return }
        isNetworkDenied = denied
        if !denied { Task { await ask { try await $0.search() } } }
    }
}

extension Notice {
    init(_ said: Said) {
        let level: Level =
            switch said.tone {
            case .good: .good
            case .warn: .now
            case .bad: .alert
            case .info, .unset, .unknown: .plain
            }
        self.init(text: said.text, level: level)
    }
}
