import SwiftUI

/// What opens: the app, or what a launch argument asks for in its place. **The Mac app has no screens yet**, so it
/// opens the gallery in a debug build, and the long list with invented songs in any other trial build.
struct StartView: View {
    var app: AppModel?

    var body: some View {
        #if DEBUG
        content
            .preferredColorScheme(Launch.isDark ? .dark : nil)
            .modifier(LargestText(isOn: Launch.hasLargestText))
        #else
        content
        #endif
    }

    @ViewBuilder private var content: some View {
        if let app { RootView(app: app) } else { other }
    }

    @ViewBuilder private var other: some View {
        #if CK_TRIAL
        if let songs = Launch.longList {
            LongListTrial(songs: songs, page: Launch.longListPage, row: Launch.longListRow)
        } else if let check = Launch.coreCheck {
            check
        } else {
            first
        }
        #else
        first
        #endif
    }

    @ViewBuilder private var first: some View {
        #if DEBUG
        if Launch.isUnitTest {
            Color(.screen)
        } else if let page = Launch.galleryPage.flatMap(GalleryPage.init) {
            GalleryPageView(page: page)
        } else {
            Gallery()
        }
        #elseif CK_TRIAL
        LongListTrial(songs: 11_000, page: nil, row: nil)
        #else
        Color(.screen)
        #endif
    }
}

#if DEBUG
private struct LargestText: ViewModifier {
    let isOn: Bool

    func body(content: Content) -> some View {
        // With a bare `if`, the system's own text size would be lost.
        content.transformEnvironment(\.dynamicTypeSize) { if isOn { $0 = .accessibility5 } }
    }
}
#endif
