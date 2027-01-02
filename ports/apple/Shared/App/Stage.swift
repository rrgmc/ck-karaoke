#if DEBUG
import CKCore
import Foundation

/// A state of the first start that needs a machine or an answer of the person, without either: for a picture, and for
/// a test that it is drawn. No session is behind it, so its buttons do nothing.
enum Stage: String, CaseIterable {
    case searching, denied, connected, downloading, failed
    /// The data folder cannot be opened. This one is real.
    case closed

    @MainActor var app: AppModel {
        let app = AppModel {
            try await Session.open(
                .thisDevice(backend: .unit, folder: URL(filePath: "/dev/null/none"), address: Launch.nowhere))
        }
        guard self != .closed else { return app }

        let words = app.words
        var connection = Connection(
            reason: .searching, said: words("Looking for a karaoke device on this network…"))
        var list = SongList(
            text: words(
                "The song list comes from the karaoke device. It downloads by itself the first time this app connects to one, which takes a few seconds."),
            canImport: true)
        switch self {
        case .searching, .denied, .closed: break
        case .connected, .downloading, .failed:
            connection = Connection(online: true, hint: words("Connected to the karaoke device"))
        }
        if self == .downloading {
            list.downloading = true
            list.text = words("Downloading the song list from the karaoke device…")
            (list.have, list.total, list.percent) = (4_200_000, 10_000_000, 42)
        }
        if self == .failed {
            list.problem = SessionError(
                code: .songListDownload,
                said: words("The song list could not be downloaded. It will be tried again on the next connection."))
        }
        app.stage([.app(AppState(offersDemo: true)), .connection(connection), .songList(list)])
        if self == .denied { app.networkIs(denied: true) }
        return app
    }
}
#endif
