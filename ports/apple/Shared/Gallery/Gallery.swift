#if DEBUG
import SwiftUI

/// Every shared piece with its samples. A debug build alone has it.
///
/// **A new piece gets a case here**, and then the pictures and the UI test include it.
enum GalleryPage: String, CaseIterable, Identifiable {
    case buttons, songs, queue, names, filters, banners, player, bar, states, folders
    /// The pieces together, in the system's own lists and bars, as the app will hold them.
    case screen

    var id: Self { self }

    /// Whether the page is a whole screen, and not a column of samples.
    var isScreen: Bool { self == .screen }

    @MainActor @ViewBuilder var samples: some View {
        switch self {
        case .buttons: ButtonSamples()
        case .songs: SongRowSamples()
        case .queue: QueueRowSamples()
        case .names: NameRowSamples()
        case .filters: FilterSamples()
        case .banners: BannerSamples()
        case .player: PlayerSamples()
        case .bar: PlayerBarSamples()
        case .states: StateSamples()
        case .folders: FolderPickerSamples()
        case .screen: ByRoom { WideSample() } narrow: { PhoneSample() }
        }
    }
}

struct Gallery: View {
    var body: some View {
        NavigationStack {
            List(GalleryPage.allCases) { page in
                NavigationLink(page.rawValue, value: page)
            }
            .navigationTitle(Text(verbatim: "Gallery"))
            .navigationDestination(for: GalleryPage.self) { page in
                GalleryPageView(page: page).navigationTitle(page.rawValue)
            }
        }
    }
}

struct GalleryPageView: View {
    let page: GalleryPage

    var body: some View {
        Group {
            if page.isScreen {
                page.samples
            } else {
                ScrollView { page.samples.padding(16) }
            }
        }
        .background(Color(.screen))
        .accessibilityIdentifier("gallery-\(page.rawValue)")
    }
}
#endif
