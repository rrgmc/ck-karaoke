import SwiftUI

/// What plays, along the bottom of a wide window, or why there is nothing to play on.
struct PlayerStrip: View {
    @Environment(AppModel.self) private var app

    var body: some View {
        if let gap = app.gap {
            PlayerAwayBar(gap: gap)
        } else {
            PlayerBar(
                now: app.control.playing(app.words), open: app.screen == .now ? nil : { app.screen = .now })
        }
    }
}
