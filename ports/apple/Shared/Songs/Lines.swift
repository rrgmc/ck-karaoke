import CKCore
import SwiftUI

/// A song of a list, with what this app can do with it.
///
/// **Its buttons come from the folders of their screens**, as extensions: the star and its folders from `Favorites`,
/// and everything that the karaoke machine answers from `Control`. The list makes one of these for each row that
/// appears, so they read no environment and make no model.
struct SongLine: View {
    let song: Song
    let list: BrowseList
    let app: AppModel
    /// Read once for all rows.
    let labels: SongRow.Labels

    var body: some View {
        SongRow(
            song: SongRow.Song(song), labels: labels, star: star, filing: filing, link: link, actions: actions,
            state: state)
    }
}

extension SongRow.Song {
    init(_ song: CKCore.Song) {
        self.init(title: song.title, artist: song.artist, number: "#\(song.id)", isFavorite: song.favorite)
    }
}

/// An artist of a list, which opens their songs.
struct ArtistLine: View {
    let artist: Artist

    var body: some View {
        NavigationLink(value: OpenedArtist(id: artist.id, name: artist.name)) {
            NameRow(kind: .artist, name: artist.name, count: artist.countText).padding(.vertical, 4)
        }
    }
}
