import SwiftUI

/// The place of the favorites in the frame. It shows nothing yet but the way to the other lists.
struct FavoritesScreen: View {
    @Environment(AppModel.self) private var app

    var body: some View {
        NavigationStack {
            VStack(spacing: 0) {
                ListSwitch().padding(.horizontal, 16)
                EmptyState(icon: .star, message: AppScreen.favorites.title(app.words)).frame(maxHeight: .infinity)
            }
            .background(Color(.screen))
            .navigationTitle(Text(verbatim: AppScreen.favorites.title(app.words)))
            .phoneTitle(isLarge: false)
        }
    }
}
