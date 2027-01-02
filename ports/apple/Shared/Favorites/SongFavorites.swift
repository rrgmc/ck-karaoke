import SwiftUI

/// The star of a song of a list, and the folders that it opens. **A row has no star yet.**
extension SongLine {
    var star: (() -> Void)? { nil }
    var filing: RowPopover? { nil }
}
