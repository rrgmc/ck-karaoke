/// Which of the two apps this is. **It is fixed when the app is built**, by the target, and this is the one
/// place that says it. So CK Queue Remote has no way to reach the unit around the queue manager.
enum AppVariant {
    /// Drives a karaoke unit.
    case karaoke
    /// Asks a queue manager for songs.
    case queueRemote

    #if CK_APP_QUEUE
    static let current = AppVariant.queueRemote
    #else
    static let current = AppVariant.karaoke
    #endif
}
