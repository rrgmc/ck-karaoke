import SwiftUI

extension View {
    /// A list on the app's own ground. The rows bring their own space above and below.
    func plainList() -> some View {
        listStyle(.plain)
            .scrollContentBackground(.hidden)
            // One point and not zero, which a Mac reports as an error for each list.
            .environment(\.defaultMinListRowHeight, 1)
            #if os(macOS)
            // The title bar has a line under it, and no room of its own.
            .safeAreaPadding(.top, 8)
            #endif
    }

    /// The rows of a `plainList`: put it on a `Group` around all of them.
    func plainRows() -> some View {
        listRowInsets(EdgeInsets(top: 0, leading: 16, bottom: 0, trailing: 16))
            // A Mac draws the line on to the edge of the window, and an iPad ends it before the row does.
            .alignmentGuide(.listRowSeparatorTrailing) { $0.width }
            .listRowBackground(Color(.screen))
            .listRowSeparatorTint(Color(.divider))
            .alignmentGuide(.listRowSeparatorLeading) { _ in 0 }
    }
}
