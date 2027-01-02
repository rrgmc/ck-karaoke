import SwiftUI

/// The place of the *Queue* screen in the frame. It shows nothing yet.
struct QueueScreen: View {
    @Environment(AppModel.self) private var app

    var body: some View {
        NavigationStack {
            EmptyState(icon: .queue, message: AppScreen.queue.title(app.words))
                .frame(maxHeight: .infinity)
                .background(Color(.screen))
                .navigationTitle(Text(verbatim: AppScreen.queue.title(app.words)))
                .phoneTitle(isLarge: false)
        }
    }
}
