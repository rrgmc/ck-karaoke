import SwiftUI

/// A screen of the app. **The sidebar of a wide window has an entry for each.** A phone has four tabs, and its
/// *Songs* tab holds the three lists.
enum AppScreen: String, CaseIterable, Identifiable, CustomStringConvertible {
    case songs, artists, favorites, now, queue, settings

    /// The tabs of a phone.
    static let tabs: [AppScreen] = [.songs, .now, .queue, .settings]
    /// What the *Songs* tab holds.
    static let lists: [AppScreen] = [.songs, .artists, .favorites]

    var id: Self { self }
    var description: String { rawValue }
    var isList: Bool { Self.lists.contains(self) }

    func title(_ words: Words) -> String {
        switch self {
        case .songs: words("Songs")
        case .artists: words("Artists")
        case .favorites: words("Favorites")
        case .now: words("Now")
        case .queue: words("Queue")
        case .settings: words("Settings")
        }
    }

    var icon: ImageResource {
        switch self {
        case .songs: .search
        case .artists: .person
        case .favorites: .star
        case .now: .note
        case .queue: .queue
        case .settings: .settings
        }
    }
}
