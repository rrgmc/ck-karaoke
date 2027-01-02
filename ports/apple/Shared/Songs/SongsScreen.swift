import CKCore
import SwiftUI

/// The songs or the artists, and the songs of one artist over them.
struct SongsScreen: View {
    /// `songs` or `artists`.
    let screen: AppScreen

    @Environment(AppModel.self) private var app

    var body: some View {
        @Bindable var songs = app.screens.songs
        NavigationStack(path: $songs.path) {
            BrowseListView(list: songs.list) { ListSwitch() }
                .navigationTitle(Text(verbatim: screen.title(app.words)))
                .phoneTitle(isLarge: false)
                .navigationDestination(for: OpenedArtist.self) { ArtistScreen(artist: $0) }
        }
        // Another song list begins with a list of its own.
        .id(ObjectIdentifier(songs))
        .task(id: ObjectIdentifier(songs)) { await songs.start(app) }
        .onChange(of: screen, initial: true) { songs.show(screen == .artists ? .artists : .songs) }
    }
}

/// The songs of one artist.
private struct ArtistScreen: View {
    let artist: OpenedArtist

    @Environment(AppModel.self) private var app

    var body: some View {
        if let opened = app.screens.songs.opened {
            BrowseListView(list: opened) {}
                .navigationTitle(Text(verbatim: opened.answer?.artist.name ?? artist.name))
                .phoneTitle(isLarge: false)
                // An artist that another song list does not have: the answer is every artist.
                .onChange(of: opened.answer?.artistID) { _, id in
                    if id == 0 { app.screens.songs.path = [] }
                }
        }
    }
}

/// Goes to another list, on a phone. A wide window has them in its sidebar.
struct ListSwitch: View {
    @Environment(AppModel.self) private var app
    @Environment(\.hasSidebar) private var hasSidebar

    var body: some View {
        if !hasSidebar {
            @Bindable var app = app
            SegmentedSwitch(
                name: app.words("Songs"), choices: AppScreen.lists.map { ($0, $0.title(app.words)) }, choice: $app.screen)
        }
    }
}

extension View {
    /// How the title of a screen stands on a phone. A Mac's stands in the title bar.
    func phoneTitle(isLarge: Bool) -> some View {
        #if os(iOS)
        navigationBarTitleDisplayMode(isLarge ? .large : .inline)
        #else
        self
        #endif
    }
}
