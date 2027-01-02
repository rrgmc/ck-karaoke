import SwiftUI

/// What the karaoke machine does with a song of a list. **A row has none of these buttons yet.**
extension SongLine {
    /// Opens the song's page on YouTube.
    var link: (() -> Void)? { nil }
    var actions: [RowAction] { [] }
    /// Where the last press on this song stands.
    var state: RowState { .idle }
}

extension ListFilters {
    /// What stands beside the filters: the place of the ⋯ that shows the extra buttons on every row.
    var extras: some View { EmptyView() }
}
