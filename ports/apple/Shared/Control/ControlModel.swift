import CKCore
import Observation

/// The song that plays and the queue, as the machine last told them. `AppModel` sets both, and its `gap` says when
/// they no longer hold.
@MainActor @Observable
final class ControlModel {
    var now = Now()
    var queue = QueueList()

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
}
