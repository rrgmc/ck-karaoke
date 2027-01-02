import SwiftUI

/// The whole app: the first start until this device has a song list, and the screens from then on.
struct RootView: View {
    @Bindable var app: AppModel

    @Environment(\.scenePhase) private var scene

    var body: some View {
        VStack(spacing: 0) {
            if app.phase == .open, app.app.demo { DemoBanner() }
            content.frame(maxWidth: .infinity, maxHeight: .infinity)
        }
        .background(Color(.screen))
        .banner(app.notices.current)
        .tint(Color(.action))
        .environment(app)
        .environment(\.words, app.words)
        .task { await app.open() }
        .onChange(of: scene) { before, now in
            // Not on `inactive`, which also comes with a look at the notifications.
            if now == .background {
                leave()
            } else if before == .background {
                app.comeBack()
            }
        }
    }

    @ViewBuilder private var content: some View {
        switch app.phase {
        case .opening:
            // It takes no time worth a word.
            Color.clear
        case .failed(let sentence):
            EmptyState(
                icon: .alert, message: sentence,
                offer: .init(title: app.words("Try again")) { Task { await app.open() } }, tint: Color(.alert)
            )
            .padding(.horizontal, 16)
        case .open:
            if app.songList?.ready != true {
                FirstStartScreen()
            } else if app.screens.songs.isStarting {
                Color.clear
                    .task(id: ObjectIdentifier(app.screens.songs)) { await app.screens.songs.start(app) }
            } else {
                ByRoom { WideFrame() } narrow: { Tabs() }
            }
        }
    }

    private func leave() {
        #if os(iOS)
        // The system gives an app that says so a few seconds more.
        let work = BackgroundWork()
        app.leave()
        Task {
            await app.finishLeaving()
            work.end()
        }
        #else
        app.leave()
        Task { await app.finishLeaving() }
        #endif
    }
}

#if os(iOS)
import UIKit

/// Work that goes on for a moment after the app left the screen.
@MainActor private final class BackgroundWork {
    private var id = UIBackgroundTaskIdentifier.invalid

    init() {
        id = UIApplication.shared.beginBackgroundTask { [weak self] in
            // The system calls this on the main thread, and ends an app that does not answer.
            MainActor.assumeIsolated { self?.end() }
        }
    }

    func end() {
        guard id != .invalid else { return }
        UIApplication.shared.endBackgroundTask(id)
        id = .invalid
    }
}
#endif

/// The tabs of a phone and of a narrow window.
private struct Tabs: View {
    @Environment(AppModel.self) private var app

    var body: some View {
        TabView(selection: tab) {
            ForEach(AppScreen.tabs) { tab in
                // The *Songs* tab shows one of the three lists.
                ScreenView(screen: tab == .songs ? app.list : tab)
                    .tabItem { Label { Text(verbatim: tab.title(app.words)) } icon: { Image(tab.icon) } }
                    .badge(badge(tab))
                    .tag(tab)
            }
        }
    }

    private var tab: Binding<AppScreen> {
        Binding { app.screen.isList ? .songs : app.screen } set: { app.screen = $0 == .songs ? app.list : $0 }
    }

    private func badge(_ tab: AppScreen) -> Text? {
        switch tab {
        case .queue where app.queueCount > 0: Text(verbatim: "\(app.queueCount)")
        // That screen says why.
        case .now where app.isLost: Text(verbatim: "!")
        default: nil
        }
    }
}

/// The sidebar and the player bar of a wide window.
private struct WideFrame: View {
    @Environment(AppModel.self) private var app

    var body: some View {
        @Bindable var app = app
        SidebarFrame(
            entries: AppScreen.allCases.map {
                SidebarEntry(
                    id: $0, title: $0.title(app.words), icon: $0.icon, count: $0 == .queue ? app.queueCount : 0)
            }, shown: $app.screen
        ) {
            ScreenView(screen: app.screen)
        } player: {
            PlayerStrip()
        }
    }
}

/// One screen. Each has a `NavigationStack` of its own.
private struct ScreenView: View {
    let screen: AppScreen

    var body: some View {
        switch screen {
        case .songs, .artists: SongsScreen(screen: screen)
        case .favorites: FavoritesScreen()
        case .now: NowScreen()
        case .queue: QueueScreen()
        case .settings: SettingsScreen()
        }
    }
}

/// Says over every screen that nothing here is real.
private struct DemoBanner: View {
    @Environment(AppModel.self) private var app

    var body: some View {
        StandingBanner(
            text: app.words("Demo: a simulated karaoke machine with invented songs"), tone: .now,
            steps: [
                .init(title: app.words("Leave the demo"), kind: .plain) {
                    Task { await app.ask { try await $0.stopDemo() } }
                }
            ]
        )
        // It is on every screen, and would take half of it in the largest text.
        .dynamicTypeSize(...(.xxxLarge))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("demo-banner")
    }
}

extension AppModel {
    /// The length of the queue, for the mark beside its name. None while no machine answers.
    var queueCount: Int { gap == nil ? control.queue.total : 0 }
}
