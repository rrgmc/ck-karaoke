import SwiftUI

/// The place of the *Settings* screen in the frame. It shows nothing yet.
struct SettingsScreen: View {
    @Environment(AppModel.self) private var app

    var body: some View {
        NavigationStack {
            EmptyState(icon: .settings, message: AppScreen.settings.title(app.words))
                .frame(maxHeight: .infinity)
                .background(Color(.screen))
                .navigationTitle(Text(verbatim: AppScreen.settings.title(app.words)))
                .phoneTitle(isLarge: false)
        }
    }
}
