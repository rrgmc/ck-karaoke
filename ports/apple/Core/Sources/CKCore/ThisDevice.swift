import Foundation

#if os(iOS)
import UIKit
#endif

/// What the app talks to. It is fixed when an app is built.
public enum Backend: String, Sendable {
    /// A karaoke unit.
    case unit
    /// A queue manager.
    case queue
}

extension SessionOptions {
    /// The options for the device that this runs on, with its languages and its time zone.
    ///
    /// - Parameters:
    ///   - folder: the app's data folder. It is made when it is not there.
    ///   - address: where the machine is, and empty to search the network for it.
    @MainActor
    public static func thisDevice(backend: Backend, folder: URL, address: String = "") -> SessionOptions {
        var options = SessionOptions(
            backend: backend.rawValue, dir: folder.path(percentEncoded: false),
            languages: Locale.preferredLanguages, address: address)
        #if os(iOS)
        // The model, such as "iPad": the system keeps the device's own name from apps.
        options.name = UIDevice.current.model
        // An app needs a permission of Apple's to send to a whole network.
        options.sweep = true
        // Go looks for the time zone in files that iOS does not have.
        options.timeZone = TimeZone.current.identifier
        options.timeZoneOffset = TimeZone.current.secondsFromGMT()
        #endif
        return options
    }
}
