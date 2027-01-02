import SwiftUI
import UIKit

@main
struct CKApp: App {
    init() {
        #if DEBUG
        GalleryPictures.runIfAsked()
        #endif
        Look.apply()
    }

    /// None when a launch argument opens something else.
    @State private var app = Launch.app()

    var body: some Scene {
        WindowGroup { StartView(app: app) }
    }
}

/// What SwiftUI has no word for.
@MainActor private enum Look {
    static func apply() {
        // The queue's length is not the system's red, which here means that something is wrong. The bar at the
        // top of an iPad stays red, because it follows no appearance.
        let bar = UITabBarAppearance()
        bar.configureWithDefaultBackground()
        for layout in [
            bar.stackedLayoutAppearance, bar.inlineLayoutAppearance, bar.compactInlineLayoutAppearance,
        ] {
            for state in [layout.normal, layout.selected] {
                state.badgeBackgroundColor = UIColor(resource: .action)
                state.badgeTextAttributes = [.foregroundColor: UIColor(resource: .onAction)]
            }
        }
        UITabBar.appearance().standardAppearance = bar
    }
}
