import SwiftUI

/// An entry of the sidebar.
struct SidebarEntry<ID: Hashable>: Identifiable {
    let id: ID
    let title: String
    let icon: ImageResource
    /// Such as how many songs are in the queue. Nothing is drawn for none.
    var count = 0
}

/// The whole app in a wide window: the screens in a sidebar, and the player along the bottom. It is the iPad's
/// layout and the Mac's. `player` is a `PlayerBar`, or a `PlayerAwayBar` of the same height.
struct SidebarFrame<ID: Hashable, Detail: View, Player: View>: View {
    let entries: [SidebarEntry<ID>]
    @Binding var shown: ID
    @ViewBuilder let detail: Detail
    @ViewBuilder let player: Player

    /// The system's button in the bar hides the sidebar and brings it back.
    @State private var columns = NavigationSplitViewVisibility.all

    var body: some View {
        VStack(spacing: 0) {
            NavigationSplitView(columnVisibility: $columns) {
                sidebar
            } detail: {
                detail
            }
            .navigationSplitViewStyle(.balanced)
            player
        }
        // The keyboard covers the player bar, which would take a sixth of what is left above it. The screens move
        // out of the keyboard's way on their own.
        .ignoresSafeArea(.keyboard, edges: .bottom)
        .environment(\.hasSidebar, true)
        .tint(Color(.action))
    }

    /// The ground of the entry that is shown. A Mac draws its own under it, 10 points from the edges, and this
    /// one covers it.
    private static var ground: (corner: CGFloat, margin: CGFloat) {
        #if os(macOS)
        (6, 9)
        #else
        (12, 0)
        #endif
    }

    private var sidebar: some View {
        List(selection: Binding<ID?> { shown } set: { if let id = $0 { shown = id } }) {
            ForEach(entries) { entry in
                SidebarRow(title: entry.title, icon: entry.icon, count: entry.count, isShown: entry.id == shown)
                    .tag(entry.id)
                    .listRowBackground(
                        RoundedRectangle(cornerRadius: Self.ground.corner)
                            .fill(Color(.action))
                            .opacity(entry.id == shown ? 1 : 0)
                            .padding(.horizontal, Self.ground.margin)
                    )
                    .accessibilityElement(children: .combine)
                    .accessibilityIdentifier("sidebar-\(entry.id)")
            }
        }
        .listStyle(.sidebar)
        .navigationSplitViewColumnWidth(min: 200, ideal: 240, max: 320)
    }
}

/// One entry. On the accent of the entry that is shown, the words and the icon have the ink of every other filled
/// button, which is dark in the dark set. The system's own is white in both, so the entry draws its ground as
/// well: the system does not say which ground it draws.
private struct SidebarRow: View {
    let title: String
    let icon: ImageResource
    let count: Int
    let isShown: Bool

    var body: some View {
        HStack(spacing: 8) {
            Label {
                Text(verbatim: title).foregroundStyle(Color(isShown ? .onAction : .text))
            } icon: {
                Image(icon).foregroundStyle(Color(isShown ? .onAction : .action))
            }
            Spacer(minLength: 0)
            if count > 0 { CountBadge(count: count, isOnAction: isShown) }
        }
    }
}

/// How many, in the accent of what can be pressed: red would mean that something is wrong.
struct CountBadge: View {
    let count: Int
    /// On the accent itself, where the two colors change places.
    var isOnAction = false

    var body: some View {
        Text(verbatim: "\(count)")
            .font(.detail.weight(.semibold).monospacedDigit())
            .foregroundStyle(Color(isOnAction ? .action : .onAction))
            .padding(.horizontal, 8)
            .padding(.vertical, 2)
            .background(Color(isOnAction ? .onAction : .action), in: .capsule)
    }
}

extension EnvironmentValues {
    /// Whether the window has the sidebar and the player bar, so that no screen draws a second way to the lists
    /// or a second player.
    @Entry var hasSidebar = false
}

/// Chooses between the two layouts of the app by the room in the window.
///
/// An iPad in a narrow split window has the tabs of a phone, and so has a large phone on its side, which is as
/// wide and has no height for the player bar. The five largest sizes of text have the tabs too: a sidebar breaks
/// each of its words there, and the player bar takes a third of the screen. A Mac always has the sidebar.
struct ByRoom<Wide: View, Narrow: View>: View {
    @ViewBuilder let wide: Wide
    @ViewBuilder let narrow: Narrow

    #if os(iOS)
    @Environment(\.horizontalSizeClass) private var width
    @Environment(\.verticalSizeClass) private var height
    @Environment(\.dynamicTypeSize) private var textSize

    var body: some View {
        if width == .regular && height == .regular && !textSize.isAccessibilitySize { wide } else { narrow }
    }
    #else
    var body: some View { wide }
    #endif
}
