/// The models of the single screens. `AppModel` makes them anew for another song list, such as the demo's.
@MainActor
final class ScreenModels {
    let songs = SongsModel()

    /// Every list reads its rows again, because its texts changed.
    func readAgain() {
        songs.readAgain()
    }
}
