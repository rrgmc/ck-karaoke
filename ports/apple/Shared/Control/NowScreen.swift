import SwiftUI

/// The place of the *Now* screen in the frame. It shows nothing yet.
struct NowScreen: View {
    @Environment(AppModel.self) private var app

    var body: some View {
        NavigationStack {
            EmptyState(icon: .note, message: AppScreen.now.title(app.words))
                .frame(maxHeight: .infinity)
                .background(Color(.screen))
                .navigationTitle(Text(verbatim: AppScreen.now.title(app.words)))
                .phoneTitle(isLarge: false)
        }
    }
}
