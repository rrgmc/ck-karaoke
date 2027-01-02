import CKCore
import Observation

/// An artist that is open over the list of artists.
struct OpenedArtist: Hashable {
    let id: Int
    /// It is empty when the app opens there again: the list tells it.
    let name: String
}

/// The songs, the artists, the artist that is open, and the place to return to.
@MainActor @Observable
final class SongsModel {
    /// The songs or the artists. They share the search and the filters.
    private(set) var list: BrowseList!
    /// The artist that is open, which is one at most.
    var path: [OpenedArtist] = [] { didSet { if path != oldValue { openArtist() } } }
    /// Their songs.
    private(set) var opened: BrowseList?

    /// Set until the place was read, so that the empty list of a new screen does not overwrite it.
    @ObservationIgnored private var isStarting = true
    @ObservationIgnored private var hasStarted = false
    @ObservationIgnored private var keeping: Task<Void, Never>?
    @ObservationIgnored private weak var app: AppModel?

    init() {
        list = makeList(BrowseRequest(mode: .songs))
    }

    private func makeList(_ request: BrowseRequest) -> BrowseList {
        let list = BrowseList(request) { [weak self] question in
            // The screens are drawn only while there is a session.
            guard let session = self?.app?.session else { throw CancellationError() }
            return try await session.browse(request: question)
        }
        // The place is kept whenever the list stands still.
        list.scroll.settled = { [weak self] in self?.placeChanged() }
        return list
    }

    /// Goes back to where somebody was, or starts at the top. The first screen that shows a list calls it.
    func start(_ app: AppModel) async {
        guard !hasStarted else { return }
        hasStarted = true
        self.app = app
        if let place = try? await app.session?.place() {
            switch place.request.mode {
            case .favorites:
                var songs = place.request
                songs.mode = .songs
                songs.folderID = 0
                songs.text = place.songText
                list.restore(songs, row: 0)
                app.screen = .favorites
            case .artists where place.request.artistID != 0:
                var artists = place.request
                artists.artistID = 0
                artists.text = ""
                list.restore(artists, row: 0)
                path = [OpenedArtist(id: place.request.artistID, name: "")]
                opened?.restore(place.request, row: place.row)
                app.screen = .artists
            case .artists:
                list.restore(place.request, row: place.row)
                app.screen = .artists
            default:
                list.restore(place.request, row: place.row)
            }
        }
        list.start()
        isStarting = false
    }

    /// Shows the songs or the artists. The search and the filters stay.
    func show(_ mode: Mode) {
        guard hasStarted, list.request.mode != mode else { return }
        path = []
        list.narrow { $0.mode = mode }
        placeChanged()
    }

    /// Changes what narrows a list, and keeps that as the place.
    func narrow(_ list: BrowseList, _ change: (inout BrowseRequest) -> Void) {
        list.narrow(change)
        placeChanged()
    }

    func readAgain() {
        list.readAgain()
        opened?.readAgain()
    }

    private func openArtist() {
        guard let artist = path.last else {
            // The language that was chosen there goes on here.
            if let opened { list.narrow { $0.languageID = opened.request.languageID } }
            opened = nil
            placeChanged()
            return
        }
        var request = list.request
        request.mode = .artists
        request.artistID = artist.id
        request.text = ""
        opened = makeList(request)
        // `start` reads it at another row.
        if !isStarting { opened?.start() }
        placeChanged()
    }

    // MARK: The place

    /// Keeps the place a moment after the last change.
    private func placeChanged() {
        guard !isStarting, let app else { return }
        keeping?.cancel()
        keeping = Task { [weak self] in
            try? await Task.sleep(for: app.waits.place)
            if !Task.isCancelled { await self?.keepPlace(app) }
        }
    }

    func keepPlace(_ app: AppModel) async {
        // Another list keeps a place of its own.
        guard !isStarting, app.list != .favorites else { return }
        let shown = opened ?? list!
        // Not `ask`: a place that could not be kept is worth no sentence.
        try? await app.session?.keepPlace(request: shown.request, row: shown.row)
    }
}
