import CKCore
import SwiftUI

#if os(iOS)
import UIKit
#endif

/// What the karaoke machine does with a song of a list. **Every row of a long list has these**, so they make only
/// what the row shows now: the words come with the labels, and a press asks for the rest.
extension SongLine {
    /// Opens a search for the song on YouTube. The demo has none, because nobody recorded its songs.
    var link: (() -> Void)? {
        if app.app.caps.demo { return nil }
        return { app.openYouTube(song) }
    }

    /// `+`, and with the ⋯ over the list the two that go before the others in the queue. A queue manager keeps the
    /// order fair, so it has none of those, and takes `+` as a request of this phone's singer.
    var actions: [RowAction] {
        let caps = app.app.caps
        let away = app.gap == nil ? nil : labels.away
        func action(
            _ action: SongAction, _ title: String, _ icon: ImageResource, _ kind: ButtonKind = .soft
        ) -> RowAction {
            RowAction(id: action.rawValue, title: title, icon: icon, kind: kind, unavailable: away) {
                app.press(action, on: song)
            }
        }
        let add =
            caps.requests
            ? action(.request, labels.request, .plus, .main) : action(.reserve, labels.add, .plus, .main)
        guard app.preferences.showActions, !caps.noCutAhead else { return [add] }
        return [add, action(.reserveTop, labels.next, .up), action(.play, labels.now, .play)]
    }

    /// Where the last press on this song stands.
    var state: RowState { app.control.songs.state(of: song.id) }
}

extension ListFilters {
    /// The ⋯ that shows the extra buttons on every row. It is off at each start, so nobody goes before the others by
    /// a slip.
    var extras: some View { ExtraButtonsSwitch(request: list.request) }
}

private struct ExtraButtonsSwitch: View {
    let request: BrowseRequest

    @Environment(AppModel.self) private var app

    var body: some View {
        // Artists and folders have no such buttons, and a queue manager offers only the one in a folder.
        let hasSongs = request.mode == .songs || request.artistID != 0 || request.folderID != 0
        if hasSongs, !app.app.caps.noCutAhead || request.folderID != 0 {
            let isOn = app.preferences.showActions
            ExtraSwitch(
                label: isOn ? app.words("Hide play-now controls") : app.words("Show play-now controls"),
                isOn: Binding { isOn } set: { app.session?.showActions(on: $0) })
        }
    }
}

extension AppModel {
    /// Runs a button of a song's row. The answer stands on the row, and the sentence of a failure over the screen.
    func press(_ action: SongAction, on song: Song) {
        control.songs.run(action.rawValue, on: song.id) { [self] in
            guard let done = await ask({ try await $0.songAction(action: action, songID: "\(song.id)") }) else {
                return RowBadge.Answer(text: words("failed"), level: .alert)
            }
            return RowBadge.Answer(done)
        }
    }

    /// The system opens the YouTube app, or else the browser. Nothing is sent to the machine.
    func openYouTube(_ song: Song) {
        guard let link = session?.youTubeLink(artist: song.artist, title: song.title), let url = URL(string: link) else {
            return
        }
        #if os(iOS)
        UIApplication.shared.open(url)
        #else
        NSWorkspace.shared.open(url)
        #endif
    }
}

extension RowBadge.Answer {
    init(_ done: SongDone) {
        // The color of a song that the machine did not confirm claims nothing.
        let level: Level =
            switch SongAction(rawValue: done.action) {
            case _ where !done.acknowledged: .plain
            case .reserveTop, .play: .now
            default: .good
            }
        self.init(text: done.label, level: level)
    }
}
