import SwiftUI

/// The list of songs, and any other that can get long. It opens at the row where somebody left it.
///
/// **It must scroll without dropped frames on the oldest iPad that iPadOS 17 runs on**, and the simulator is too
/// fast to show a mistake. So:
///
/// - It is a `List`, which uses its rows again. A `LazyVStack` in a `ScrollView` builds each one anew.
/// - Each element of its `ForEach` is exactly one view, which the stack here makes sure of.
/// - Nothing that a view watches changes while it scrolls. `ListScroll` has the place, and no view reads it.
/// - Exactly one row stands above the first one, with `top` in it. `ListScroll` counts on it.
struct LongList<Top: View, Row: View, End: View>: View {
    let count: Int
    /// It outlives the list, in the model of the screen.
    let scroll: ListScroll
    /// The row to open at, as soon as there are rows.
    var start: Int?
    /// Called once the list stands there.
    var arrived: () -> Void = {}
    /// Called for each row that appears less than a screen before the end, so that nobody meets the end.
    var nearTheEnd: () -> Void = {}
    /// What scrolls with the rows above the first one, such as how many there are.
    @ViewBuilder let top: Top
    @ViewBuilder let row: (Int) -> Row
    /// What stands after the last row, such as a spinner while there is more.
    @ViewBuilder let end: End

    @State private var hasArrived = false

    private var isOnItsWay: Bool { !hasArrived && count > 0 && (start ?? 0) > 0 }

    var body: some View {
        List {
            Group {
                VStack(alignment: .leading, spacing: 8) { top }
                    .frame(maxWidth: .infinity, alignment: .leading)
                    .padding(.top, 8)
                    .background(ListFinder(scroll: scroll))
                    .listRowSeparator(.hidden)
                ForEach(0..<count, id: \.self) { index in
                    // With a bare `if`, the list would build every loaded row to count them, again with each
                    // page.
                    VStack(spacing: 0) { row(index) }
                        .onAppear { if index >= count - 15 { nearTheEnd() } }
                }
                end.listRowSeparator(.hidden)
            }
            .plainRows()
        }
        .plainList()
        .scrollDismissesKeyboard(.immediately)
        #if os(iOS)
        // An iPad that is turned gives every row another height. The width does not change while the list scrolls.
        .onGeometryChange(for: CGFloat.self, of: \.size.width) { _ in scroll.hold() }
        #endif
        // Nobody sees the top of the list on the way to another place.
        .opacity(isOnItsWay ? 0 : 1)
        .task(id: isOnItsWay) {
            guard isOnItsWay, let start else { return }
            await scroll.go(to: min(start, count - 1))
            // Otherwise this view is gone, and the next one goes there.
            guard !Task.isCancelled else { return }
            hasArrived = true
            arrived()
        }
    }
}
