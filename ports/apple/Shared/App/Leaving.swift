import SwiftUI

/// What happens to the connection when the app leaves the screen.
///
/// **The app holds it as long as the system lets it run**, so that a look at another app costs nothing, and closes it
/// before the system freezes the app. A frozen app is silent, and the unit would keep one of its few places for it.
/// When the app returns it connects again, without a tap.
@MainActor
final class Leaving {
    /// The time that the system gives an app after it left the screen. A test has its own.
    struct Grace {
        /// Asks for the time. The system calls `expired` when it ends sooner than it said.
        var begin: @MainActor (_ expired: @escaping @MainActor () -> Void) -> Void
        /// How much is left, in seconds.
        var left: @MainActor () -> Double
        /// Gives back what is left. The system may freeze the app from then on.
        var end: @MainActor () -> Void
    }

    /// How long the connection is held at most, in seconds.
    static let hold = 25.0
    /// How much time has to be left to close it. That takes one second, and three when the unit does not answer.
    static let margin = 5.0

    private let app: AppModel
    private let grace: Grace
    private let tick: Duration
    private var holding: Task<Void, Never>?
    /// Whether the connection was given up since the app left.
    private var hasGivenUp = false
    private var isGone = false

    init(_ app: AppModel, grace: Grace, tick: Duration = .seconds(1)) {
        self.app = app
        self.grace = grace
        self.tick = tick
    }

    /// The app left the screen.
    func leave() {
        guard !isGone else { return }
        isGone = true
        hasGivenUp = false
        grace.begin { [weak self] in self?.giveUp() }
        holding = Task { [weak self, tick] in
            // At once, because the person may end the app from now on.
            await self?.app.keepPlaces()
            let clock = ContinuousClock()
            let start = clock.now
            while let self, !Task.isCancelled {
                if grace.left() <= Self.margin || clock.now - start >= .seconds(Self.hold) { return giveUp() }
                try? await Task.sleep(for: tick)
            }
        }
    }

    /// The app is in front again. A connection that was held all the time is as it was.
    func comeBack() {
        guard isGone else { return }
        isGone = false
        holding?.cancel()
        holding = nil
        if hasGivenUp { app.comeBack() }
        grace.end()
    }

    private func giveUp() {
        guard isGone, !hasGivenUp else { return }
        hasGivenUp = true
        app.leave()
        Task {
            await app.finishLeaving()
            // An app that is back already goes on, and has given the time back.
            if isGone, hasGivenUp { grace.end() }
        }
    }

    /// The person ends the app. This waits until the machine knows, because nothing of the app runs afterwards.
    func end() {
        guard let session = app.session else { return }
        app.leave()
        let told = DispatchSemaphore(value: 0)
        Task.detached {
            try? await session.waitSuspended()
            told.signal()
        }
        _ = told.wait(timeout: .now() + 3.5)
    }
}

#if os(iOS)
import UIKit

extension Leaving {
    /// The one of an app, which also closes the connection when the person ends the app. **The observer keeps it**:
    /// the system takes the screens down before it says that the app ends.
    fileprivate static func ofTheSystem(_ app: AppModel) -> Leaving {
        let leaving = Leaving(app, grace: .system)
        NotificationCenter.default.addObserver(
            forName: UIApplication.willTerminateNotification, object: nil, queue: nil
        ) { _ in
            // The system tells it on the main thread.
            MainActor.assumeIsolated { leaving.end() }
        }
        return leaving
    }
}

extension Leaving.Grace {
    /// About 30 seconds, for an app that asks.
    static var system: Self {
        let work = BackgroundWork()
        return Self(
            begin: { work.begin($0) }, left: { UIApplication.shared.backgroundTimeRemaining }, end: { work.end() })
    }
}

@MainActor private final class BackgroundWork {
    private var id = UIBackgroundTaskIdentifier.invalid

    func begin(_ expired: @escaping @MainActor () -> Void) {
        end()
        id = UIApplication.shared.beginBackgroundTask(withName: "connection") {
            // The system calls this on the main thread, and ends an app that does not give the time back soon.
            MainActor.assumeIsolated { expired() }
        }
    }

    func end() {
        guard id != .invalid else { return }
        UIApplication.shared.endBackgroundTask(id)
        id = .invalid
    }
}
#endif

extension View {
    /// Holds and closes the app's connection as the app leaves the screen and returns.
    func closesTheConnection(of app: AppModel) -> some View { modifier(ClosesTheConnection(app: app)) }
}

private struct ClosesTheConnection: ViewModifier {
    let app: AppModel

    @Environment(\.scenePhase) private var scene
    #if os(iOS)
    @State private var leaving: Leaving?
    #endif

    func body(content: Content) -> some View {
        content
            .onChange(of: scene) { before, now in
                // Not on `inactive`, which also comes with a look at the notifications.
                if now == .background { leave() } else if before == .background { comeBack() }
            }
            #if os(iOS)
            .onAppear { if leaving == nil { leaving = .ofTheSystem(app) } }
            #endif
    }

    private func leave() {
        #if os(iOS)
        leaving?.leave()
        #else
        app.leave()
        Task { await app.finishLeaving() }
        #endif
    }

    private func comeBack() {
        #if os(iOS)
        leaving?.comeBack()
        #else
        app.comeBack()
        #endif
    }
}
