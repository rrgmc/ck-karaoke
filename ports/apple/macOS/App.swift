import SwiftUI

/// The Mac app. It has no screens yet: a debug build opens the gallery.
@main
struct CKApp: App {
    @NSApplicationDelegateAdaptor private var delegate: AppDelegate

    private static let name = Bundle.main.object(forInfoDictionaryKey: "CFBundleDisplayName") as? String ?? ""

    var body: some Scene {
        Window(Text(verbatim: Self.name), id: "main") {
            StartView().frame(minWidth: 720, minHeight: 440)
        }
        .defaultSize(width: 1040, height: 720)
    }
}

final class AppDelegate: NSObject, NSApplicationDelegate {
    /// There is one window, and nothing goes on without it.
    func applicationShouldTerminateAfterLastWindowClosed(_ sender: NSApplication) -> Bool { true }
}
