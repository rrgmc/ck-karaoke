import CKCore
import Foundation

extension AppModel {
    /// Takes the song list from a file that somebody chose, and answers with a sentence when it cannot.
    func importSongs(from file: URL) async -> String? {
        do {
            let copy = try await SongListFile.copied(file)
            defer { try? FileManager.default.removeItem(at: copy) }
            return await attempt { _ = try await $0.importSongs(path: copy.path(percentEncoded: false)) }
        } catch {
            return Self.sentence(of: error)
        }
    }
}

enum SongListFile {
    /// Copies a file that another app holds to a place where the Go core may read it. The file may still have to
    /// come from iCloud, so this does not run on the main thread.
    static func copied(_ file: URL) async throws -> URL {
        try await Task.detached {
            let isLent = file.startAccessingSecurityScopedResource()
            defer { if isLent { file.stopAccessingSecurityScopedResource() } }
            let copy = URL.temporaryDirectory.appending(path: "\(UUID().uuidString).db")
            var refusal: NSError?
            var result = Result<Void, any Error>.success(())
            NSFileCoordinator().coordinate(readingItemAt: file, error: &refusal) { place in
                result = Result { try FileManager.default.copyItem(at: place, to: copy) }
            }
            if let refusal { throw refusal }
            try result.get()
            return copy
        }.value
    }
}
