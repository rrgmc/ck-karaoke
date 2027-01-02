// Written by internal/cmd/gennative from the Go types of the packages session and flows. Do not edit it.

/// Access is the queue manager this app uses, and what it may do there.
public struct Access: Codable, Hashable, Sendable {
    /// `name` and `address` identify the queue manager.
    public var name: String
    public var address: String
    /// `level` is what this app may do there: "view", "request", "queue", "control" or "host". `room` is what
    /// everybody may do without a code. The texts say them in words.
    public var level: String
    public var levelText: String
    public var room: String
    public var roomText: String
    /// `hasCode` reports a code in use.
    public var hasCode: Bool
    /// `problem` is why the rest could not be read, or nil.
    public var problem: SessionError?

    public init(
        name: String = "",
        address: String = "",
        level: String = "",
        levelText: String = "",
        room: String = "",
        roomText: String = "",
        hasCode: Bool = false,
        problem: SessionError? = nil
    ) {
        self.name = name
        self.address = address
        self.level = level
        self.levelText = levelText
        self.room = room
        self.roomText = roomText
        self.hasCode = hasCode
        self.problem = problem
    }

    enum CodingKeys: String, CodingKey {
        case name
        case address
        case level
        case levelText = "level_text"
        case room
        case roomText = "room_text"
        case hasCode = "has_code"
        case problem
    }
}

/// AppState is which app this is, and which screens it has now.
public struct AppState: Codable, Hashable, Sendable {
    public var name: String
    public var backend: String
    public var version: String
    /// `demo` is set while the demo is open, and `offersDemo` when there is one.
    public var demo: Bool
    public var offersDemo: Bool
    /// `hasMySongs` and `hasAccess` are for an app that asks a queue manager, and `hasHost` for one that
    /// holds the host's level there.
    public var hasMySongs: Bool
    public var hasAccess: Bool
    public var hasHost: Bool
    /// `caps` says which buttons the machine has.
    public var caps: Capabilities

    public init(
        name: String = "",
        backend: String = "",
        version: String = "",
        demo: Bool = false,
        offersDemo: Bool = false,
        hasMySongs: Bool = false,
        hasAccess: Bool = false,
        hasHost: Bool = false,
        caps: Capabilities = Capabilities()
    ) {
        self.name = name
        self.backend = backend
        self.version = version
        self.demo = demo
        self.offersDemo = offersDemo
        self.hasMySongs = hasMySongs
        self.hasAccess = hasAccess
        self.hasHost = hasHost
        self.caps = caps
    }

    enum CodingKeys: String, CodingKey {
        case name
        case backend
        case version
        case demo
        case offersDemo = "offers_demo"
        case hasMySongs = "has_my_songs"
        case hasAccess = "has_access"
        case hasHost = "has_host"
        case caps
    }
}

/// Artist is one row of the artist list.
public struct Artist: Codable, Hashable, Sendable {
    public var id: Int
    public var name: String
    public var songs: Int
    public var countText: String

    public init(
        id: Int = 0,
        name: String = "",
        songs: Int = 0,
        countText: String = ""
    ) {
        self.id = id
        self.name = name
        self.songs = songs
        self.countText = countText
    }

    enum CodingKeys: String, CodingKey {
        case id
        case name
        case songs
        case countText = "count_text"
    }
}

/// BackupContents is what a backup taken now would hold.
public struct BackupContents: Codable, Hashable, Sendable {
    /// `folders` leaves out the empty ones, because they are left out of the file: promising four folders and
    /// writing three is worse than saying three.
    public var folders: [Folder]
    public var songs: Int
    /// `text` is "12 songs in 3 folders".
    public var text: String
    /// `filename` is the name to offer for the file.
    public var filename: String

    public init(
        folders: [Folder] = [],
        songs: Int = 0,
        text: String = "",
        filename: String = ""
    ) {
        self.folders = folders
        self.songs = songs
        self.text = text
        self.filename = filename
    }

    enum CodingKeys: String, CodingKey {
        case folders
        case songs
        case text
        case filename
    }

    public init(from decoder: any Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        folders = try values.decodeIfPresent([Folder].self, forKey: .folders) ?? []
        songs = try values.decode(Int.self, forKey: .songs)
        text = try values.decode(String.self, forKey: .text)
        filename = try values.decode(String.self, forKey: .filename)
    }
}

/// BackupFile is a backup to save.
public struct BackupFile: Codable, Hashable, Sendable {
    public var name: String
    public var content: String
    public var folders: Int
    public var songs: Int

    public init(
        name: String = "",
        content: String = "",
        folders: Int = 0,
        songs: Int = 0
    ) {
        self.name = name
        self.content = content
        self.folders = folders
        self.songs = songs
    }

    enum CodingKeys: String, CodingKey {
        case name
        case content
        case folders
        case songs
    }
}

/// BackupRead is what a backup file holds, to ask before restoring it.
public struct BackupRead: Codable, Hashable, Sendable {
    public var folders: Int
    public var songs: Int
    public var text: String

    public init(
        folders: Int = 0,
        songs: Int = 0,
        text: String = ""
    ) {
        self.folders = folders
        self.songs = songs
        self.text = text
    }

    enum CodingKeys: String, CodingKey {
        case folders
        case songs
        case text
    }
}

/// Browse is one part of a list, and the sentences around it. The request in it is what was read: an artist
/// or a folder that is gone is zero again.
public struct Browse: Codable, Hashable, Sendable {
    public var mode: Mode
    /// `text` is what the search box holds.
    public var text: String
    /// `languageID` keeps one language; zero means all of them.
    public var languageID: Int
    /// `letter` keeps one initial: "A".."Z", or "0" for the titles that start with a digit. Empty is the
    /// whole alphabet.
    public var letter: String
    /// `artistID` and `folderID` open one artist or one favorites folder.
    public var artistID: Int
    public var folderID: Int
    /// `offset` is the first row, and `limit` how many; zero means PageSize.
    public var offset: Int
    public var limit: Int
    /// `title` names the list, and `placeholder` is for its empty search box.
    public var title: String
    public var placeholder: String
    /// `countText` is the number of matches.
    public var countText: String
    /// `emptyText` is what to say in place of a list with no rows.
    public var emptyText: String
    /// `languageFilter` and `letterFilter` say which filters this list offers.
    public var languageFilter: Bool
    public var letterFilter: Bool
    /// `artist` and `folder` are the open ones.
    public var artist: CatalogArtist
    public var folder: FavoritesFolder
    public var languages: [CatalogLanguage]
    /// One of these holds the rows.
    public var songs: [Song]
    public var artists: [Artist]
    public var folders: [Folder]
    public var total: Int
    public var nextOffset: Int
    public var hasMore: Bool

    public init(
        mode: Mode = .unset,
        text: String = "",
        languageID: Int = 0,
        letter: String = "",
        artistID: Int = 0,
        folderID: Int = 0,
        offset: Int = 0,
        limit: Int = 0,
        title: String = "",
        placeholder: String = "",
        countText: String = "",
        emptyText: String = "",
        languageFilter: Bool = false,
        letterFilter: Bool = false,
        artist: CatalogArtist = CatalogArtist(),
        folder: FavoritesFolder = FavoritesFolder(),
        languages: [CatalogLanguage] = [],
        songs: [Song] = [],
        artists: [Artist] = [],
        folders: [Folder] = [],
        total: Int = 0,
        nextOffset: Int = 0,
        hasMore: Bool = false
    ) {
        self.mode = mode
        self.text = text
        self.languageID = languageID
        self.letter = letter
        self.artistID = artistID
        self.folderID = folderID
        self.offset = offset
        self.limit = limit
        self.title = title
        self.placeholder = placeholder
        self.countText = countText
        self.emptyText = emptyText
        self.languageFilter = languageFilter
        self.letterFilter = letterFilter
        self.artist = artist
        self.folder = folder
        self.languages = languages
        self.songs = songs
        self.artists = artists
        self.folders = folders
        self.total = total
        self.nextOffset = nextOffset
        self.hasMore = hasMore
    }

    enum CodingKeys: String, CodingKey {
        case mode
        case text
        case languageID = "language_id"
        case letter
        case artistID = "artist_id"
        case folderID = "folder_id"
        case offset
        case limit
        case title
        case placeholder
        case countText = "count_text"
        case emptyText = "empty_text"
        case languageFilter = "language_filter"
        case letterFilter = "letter_filter"
        case artist
        case folder
        case languages
        case songs
        case artists
        case folders
        case total
        case nextOffset = "next_offset"
        case hasMore = "has_more"
    }

    public init(from decoder: any Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        mode = try values.decode(Mode.self, forKey: .mode)
        text = try values.decode(String.self, forKey: .text)
        languageID = try values.decode(Int.self, forKey: .languageID)
        letter = try values.decode(String.self, forKey: .letter)
        artistID = try values.decode(Int.self, forKey: .artistID)
        folderID = try values.decode(Int.self, forKey: .folderID)
        offset = try values.decode(Int.self, forKey: .offset)
        limit = try values.decode(Int.self, forKey: .limit)
        title = try values.decode(String.self, forKey: .title)
        placeholder = try values.decode(String.self, forKey: .placeholder)
        countText = try values.decode(String.self, forKey: .countText)
        emptyText = try values.decode(String.self, forKey: .emptyText)
        languageFilter = try values.decode(Bool.self, forKey: .languageFilter)
        letterFilter = try values.decode(Bool.self, forKey: .letterFilter)
        artist = try values.decode(CatalogArtist.self, forKey: .artist)
        folder = try values.decode(FavoritesFolder.self, forKey: .folder)
        languages = try values.decodeIfPresent([CatalogLanguage].self, forKey: .languages) ?? []
        songs = try values.decodeIfPresent([Song].self, forKey: .songs) ?? []
        artists = try values.decodeIfPresent([Artist].self, forKey: .artists) ?? []
        folders = try values.decodeIfPresent([Folder].self, forKey: .folders) ?? []
        total = try values.decode(Int.self, forKey: .total)
        nextOffset = try values.decode(Int.self, forKey: .nextOffset)
        hasMore = try values.decode(Bool.self, forKey: .hasMore)
    }
}

/// BrowseRequest says which list to read, and which part of it.
public struct BrowseRequest: Codable, Hashable, Sendable {
    public var mode: Mode
    /// `text` is what the search box holds.
    public var text: String
    /// `languageID` keeps one language; zero means all of them.
    public var languageID: Int
    /// `letter` keeps one initial: "A".."Z", or "0" for the titles that start with a digit. Empty is the
    /// whole alphabet.
    public var letter: String
    /// `artistID` and `folderID` open one artist or one favorites folder.
    public var artistID: Int
    public var folderID: Int
    /// `offset` is the first row, and `limit` how many; zero means PageSize.
    public var offset: Int
    public var limit: Int

    public init(
        mode: Mode = .unset,
        text: String = "",
        languageID: Int = 0,
        letter: String = "",
        artistID: Int = 0,
        folderID: Int = 0,
        offset: Int = 0,
        limit: Int = 0
    ) {
        self.mode = mode
        self.text = text
        self.languageID = languageID
        self.letter = letter
        self.artistID = artistID
        self.folderID = folderID
        self.offset = offset
        self.limit = limit
    }

    enum CodingKeys: String, CodingKey {
        case mode
        case text
        case languageID = "language_id"
        case letter
        case artistID = "artist_id"
        case folderID = "folder_id"
        case offset
        case limit
    }
}

/// Capabilities says what a backend can do. The zero value is the unit's.
public struct Capabilities: Codable, Hashable, Sendable {
    /// `requests`: a song is requested for this phone's singer rather than put on the queue directly, and the
    /// My songs screen is offered. The backend implements Singer.
    public var requests: Bool
    /// `entryIds`: queue entries carry an id and are moved and removed by it.
    public var entryIds: Bool
    /// `noMixer`: no key, tempo, volume, echo or melody controls, and no Next button beside Skip.
    public var noMixer: Bool
    /// `noCutAhead`: no "play next" or "play now".
    public var noCutAhead: Bool
    /// `demo`: the machine is simulated and its songs are invented. The screens say so, and leave out what
    /// makes sense only for real songs.
    public var demo: Bool

    public init(
        requests: Bool = false,
        entryIds: Bool = false,
        noMixer: Bool = false,
        noCutAhead: Bool = false,
        demo: Bool = false
    ) {
        self.requests = requests
        self.entryIds = entryIds
        self.noMixer = noMixer
        self.noCutAhead = noCutAhead
        self.demo = demo
    }

    enum CodingKeys: String, CodingKey {
        case requests
        case entryIds = "entry_ids"
        case noMixer = "no_mixer"
        case noCutAhead = "no_cut_ahead"
        case demo
    }
}

/// Artist is a performer in the catalogue.
///
/// Names are stored truncated to 24 characters, so long ones arrive clipped ("Zezé Di Camargo e Lucian").
/// That is the device's data, not a bug here.
public struct CatalogArtist: Codable, Hashable, Sendable {
    public var id: Int
    public var name: String
    public var songs: Int

    public init(
        id: Int = 0,
        name: String = "",
        songs: Int = 0
    ) {
        self.id = id
        self.name = name
        self.songs = songs
    }

    enum CodingKeys: String, CodingKey {
        case id
        case name
        case songs
    }
}

/// Info describes the catalogue.
public struct CatalogInfo: Codable, Hashable, Sendable {
    public var project: String
    public var productID: Int
    public var version: Int
    public var songs: Int
    public var artists: Int

    public init(
        project: String = "",
        productID: Int = 0,
        version: Int = 0,
        songs: Int = 0,
        artists: Int = 0
    ) {
        self.project = project
        self.productID = productID
        self.version = version
        self.songs = songs
        self.artists = artists
    }

    enum CodingKeys: String, CodingKey {
        case project
        case productID = "product_id"
        case version
        case songs
        case artists
    }
}

/// Language is a catalogue language and how many songs it holds.
public struct CatalogLanguage: Codable, Hashable, Sendable {
    public var id: Int
    public var name: String
    public var songs: Int

    public init(
        id: Int = 0,
        name: String = "",
        songs: Int = 0
    ) {
        self.id = id
        self.name = name
        self.songs = songs
    }

    enum CodingKeys: String, CodingKey {
        case id
        case name
        case songs
    }
}

/// Code names a kind of failure, for an app that reacts to it.
public enum Code: RawRepresentable, Codable, Hashable, Sendable {
    /// `Code.failed` is a failure with no code of its own. Its sentence is the error itself.
    case failed
    case offline
    case noDevice
    case noQueueManager
    case busy
    case notPlaying
    case queueManager
    case away
    case needsCode
    case nameRequired
    case requestsClosed
    case wrongCode
    case unsupported
    case folderNoName
    case folderDuplicate
    case lastFolder
    case noFolder
    case badShareCode
    case damagedShareCode
    case nothingToShare
    case folderTooLarge
    case badBackup
    case newerBackup
    case emptyBackup
    case backupTooLarge
    case nothingIncoming
    case noSongList
    case songListDownload
    case songListTooLarge
    case notASongList
    case noFile
    case nameEmpty
    case codeEmpty
    case badAddress
    case closed
    /// These come from package ports/native, which Swift and Kotlin call. `Code.badInput` and
    /// `Code.unknownStep` are faults of the app, and `Code.internal` is one inside a step. `Code.canceled`
    /// ends a wait that the app gave up.
    case badInput
    case unknownStep
    case `internal`
    case canceled
    /// Nothing was said: an empty text in Go.
    case unset
    /// A value that this app does not know.
    case unknown(String)

    public init(rawValue: String) {
        switch rawValue {
        case "failed": self = .failed
        case "offline": self = .offline
        case "no-device": self = .noDevice
        case "no-queue-manager": self = .noQueueManager
        case "busy": self = .busy
        case "not-playing": self = .notPlaying
        case "queue-manager": self = .queueManager
        case "away": self = .away
        case "needs-code": self = .needsCode
        case "name-required": self = .nameRequired
        case "requests-closed": self = .requestsClosed
        case "wrong-code": self = .wrongCode
        case "unsupported": self = .unsupported
        case "folder-no-name": self = .folderNoName
        case "folder-duplicate": self = .folderDuplicate
        case "last-folder": self = .lastFolder
        case "no-folder": self = .noFolder
        case "bad-share-code": self = .badShareCode
        case "damaged-share-code": self = .damagedShareCode
        case "nothing-to-share": self = .nothingToShare
        case "folder-too-large": self = .folderTooLarge
        case "bad-backup": self = .badBackup
        case "newer-backup": self = .newerBackup
        case "empty-backup": self = .emptyBackup
        case "backup-too-large": self = .backupTooLarge
        case "nothing-incoming": self = .nothingIncoming
        case "no-song-list": self = .noSongList
        case "song-list-download": self = .songListDownload
        case "song-list-too-large": self = .songListTooLarge
        case "not-a-song-list": self = .notASongList
        case "no-file": self = .noFile
        case "name-empty": self = .nameEmpty
        case "code-empty": self = .codeEmpty
        case "bad-address": self = .badAddress
        case "closed": self = .closed
        case "bad-input": self = .badInput
        case "unknown-step": self = .unknownStep
        case "internal": self = .internal
        case "canceled": self = .canceled
        case "": self = .unset
        default: self = .unknown(rawValue)
        }
    }

    public var rawValue: String {
        switch self {
        case .failed: "failed"
        case .offline: "offline"
        case .noDevice: "no-device"
        case .noQueueManager: "no-queue-manager"
        case .busy: "busy"
        case .notPlaying: "not-playing"
        case .queueManager: "queue-manager"
        case .away: "away"
        case .needsCode: "needs-code"
        case .nameRequired: "name-required"
        case .requestsClosed: "requests-closed"
        case .wrongCode: "wrong-code"
        case .unsupported: "unsupported"
        case .folderNoName: "folder-no-name"
        case .folderDuplicate: "folder-duplicate"
        case .lastFolder: "last-folder"
        case .noFolder: "no-folder"
        case .badShareCode: "bad-share-code"
        case .damagedShareCode: "damaged-share-code"
        case .nothingToShare: "nothing-to-share"
        case .folderTooLarge: "folder-too-large"
        case .badBackup: "bad-backup"
        case .newerBackup: "newer-backup"
        case .emptyBackup: "empty-backup"
        case .backupTooLarge: "backup-too-large"
        case .nothingIncoming: "nothing-incoming"
        case .noSongList: "no-song-list"
        case .songListDownload: "song-list-download"
        case .songListTooLarge: "song-list-too-large"
        case .notASongList: "not-a-song-list"
        case .noFile: "no-file"
        case .nameEmpty: "name-empty"
        case .codeEmpty: "code-empty"
        case .badAddress: "bad-address"
        case .closed: "closed"
        case .badInput: "bad-input"
        case .unknownStep: "unknown-step"
        case .internal: "internal"
        case .canceled: "canceled"
        case .unset: ""
        case .unknown(let value): value
        }
    }
}

/// Connection is whether the karaoke machine is there.
public struct Connection: Codable, Hashable, Sendable {
    public var online: Bool
    /// `address` is where the machine is, or was last. Empty while none is known.
    public var address: String
    public var reason: Reason
    /// `said` tells what is wrong, and is empty while online.
    public var said: String
    /// `title` names the state for a screen reader, and `hint` says it in a few words more.
    public var title: String
    public var hint: String

    public init(
        online: Bool = false,
        address: String = "",
        reason: Reason = .unset,
        said: String = "",
        title: String = "",
        hint: String = ""
    ) {
        self.online = online
        self.address = address
        self.reason = reason
        self.said = said
        self.title = title
        self.hint = hint
    }

    enum CodingKeys: String, CodingKey {
        case online
        case address
        case reason
        case said
        case title
        case hint
    }
}

/// Control is a transport or mixer action.
public enum Control: RawRepresentable, Codable, Hashable, Sendable {
    case pause
    case stop
    case next
    case skip
    case `repeat`
    case melody
    /// The key and the tempo move by the amount.
    case key
    case tempo
    case resetKey
    case resetTempo
    /// The volumes are set to the amount. `Control.reverb` is the echo.
    case volume
    case mic
    case reverb
    /// Nothing was said: an empty text in Go.
    case unset
    /// A value that this app does not know.
    case unknown(String)

    public init(rawValue: String) {
        switch rawValue {
        case "pause": self = .pause
        case "stop": self = .stop
        case "next": self = .next
        case "skip": self = .skip
        case "repeat": self = .repeat
        case "melody": self = .melody
        case "key": self = .key
        case "tempo": self = .tempo
        case "reset-key": self = .resetKey
        case "reset-tempo": self = .resetTempo
        case "volume": self = .volume
        case "mic": self = .mic
        case "reverb": self = .reverb
        case "": self = .unset
        default: self = .unknown(rawValue)
        }
    }

    public var rawValue: String {
        switch self {
        case .pause: "pause"
        case .stop: "stop"
        case .next: "next"
        case .skip: "skip"
        case .repeat: "repeat"
        case .melody: "melody"
        case .key: "key"
        case .tempo: "tempo"
        case .resetKey: "reset-key"
        case .resetTempo: "reset-tempo"
        case .volume: "volume"
        case .mic: "mic"
        case .reverb: "reverb"
        case .unset: ""
        case .unknown(let value): value
        }
    }
}

/// EntryAction is one of a queue entry's buttons.
public enum EntryAction: RawRepresentable, Codable, Hashable, Sendable {
    case up
    case down
    case remove
    /// Nothing was said: an empty text in Go.
    case unset
    /// A value that this app does not know.
    case unknown(String)

    public init(rawValue: String) {
        switch rawValue {
        case "up": self = .up
        case "down": self = .down
        case "remove": self = .remove
        case "": self = .unset
        default: self = .unknown(rawValue)
        }
    }

    public var rawValue: String {
        switch self {
        case .up: "up"
        case .down: "down"
        case .remove: "remove"
        case .unset: ""
        case .unknown(let value): value
        }
    }
}

/// Evening is what the host runs the evening with.
public struct Evening: Codable, Hashable, Sendable {
    /// `accepting` reports whether phones may request songs.
    public var accepting: Bool
    public var waiting: [WaitingSong]
    public var singers: [EveningGuest]
    /// `problem` is why the rest could not be read, or nil.
    public var problem: SessionError?

    public init(
        accepting: Bool = false,
        waiting: [WaitingSong] = [],
        singers: [EveningGuest] = [],
        problem: SessionError? = nil
    ) {
        self.accepting = accepting
        self.waiting = waiting
        self.singers = singers
        self.problem = problem
    }

    enum CodingKeys: String, CodingKey {
        case accepting
        case waiting
        case singers
        case problem
    }

    public init(from decoder: any Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        accepting = try values.decode(Bool.self, forKey: .accepting)
        waiting = try values.decodeIfPresent([WaitingSong].self, forKey: .waiting) ?? []
        singers = try values.decodeIfPresent([EveningGuest].self, forKey: .singers) ?? []
        problem = try values.decodeIfPresent(SessionError.self, forKey: .problem)
    }
}

/// EveningGuest is one of the evening's singers.
public struct EveningGuest: Codable, Hashable, Sendable {
    public var id: String
    public var name: String
    /// `phone` is false for a singer the host added.
    public var phone: Bool
    /// `shown` is the name, or what to show in its place.
    public var shown: String

    public init(
        id: String = "",
        name: String = "",
        phone: Bool = false,
        shown: String = ""
    ) {
        self.id = id
        self.name = name
        self.phone = phone
        self.shown = shown
    }

    enum CodingKeys: String, CodingKey {
        case id
        case name
        case phone
        case shown
    }
}

/// Folder is a named collection of songs.
public struct FavoritesFolder: Codable, Hashable, Sendable {
    public var id: Int
    public var name: String
    public var songs: Int

    public init(
        id: Int = 0,
        name: String = "",
        songs: Int = 0
    ) {
        self.id = id
        self.name = name
        self.songs = songs
    }

    enum CodingKeys: String, CodingKey {
        case id
        case name
        case songs
    }
}

/// Filed is the answer to a change of the favorites.
public struct Filed: Codable, Hashable, Sendable {
    public var said: Said
    /// `folder` is the one that was made or renamed, and zero otherwise.
    public var folder: FavoritesFolder
    /// `picker` is the folder picker as it is now, for a change that named a song.
    public var picker: FolderChoices?

    public init(
        said: Said = Said(),
        folder: FavoritesFolder = FavoritesFolder(),
        picker: FolderChoices? = nil
    ) {
        self.said = said
        self.folder = folder
        self.picker = picker
    }

    enum CodingKeys: String, CodingKey {
        case said
        case folder
        case picker
    }
}

/// Folder is one favorites folder in a list.
public struct Folder: Codable, Hashable, Sendable {
    public var id: Int
    public var name: String
    public var songs: Int
    public var countText: String

    public init(
        id: Int = 0,
        name: String = "",
        songs: Int = 0,
        countText: String = ""
    ) {
        self.id = id
        self.name = name
        self.songs = songs
        self.countText = countText
    }

    enum CodingKeys: String, CodingKey {
        case id
        case name
        case songs
        case countText = "count_text"
    }
}

/// `FolderChoices` is what the folder picker of one song shows.
public struct FolderChoices: Codable, Hashable, Sendable {
    public var songID: Int
    public var title: String
    public var artist: String
    public var folders: [PickerFolder]
    /// `favorite` reports whether the song is in any of them.
    public var favorite: Bool
    /// `allowDelete` offers to delete folders.
    public var allowDelete: Bool

    public init(
        songID: Int = 0,
        title: String = "",
        artist: String = "",
        folders: [PickerFolder] = [],
        favorite: Bool = false,
        allowDelete: Bool = false
    ) {
        self.songID = songID
        self.title = title
        self.artist = artist
        self.folders = folders
        self.favorite = favorite
        self.allowDelete = allowDelete
    }

    enum CodingKeys: String, CodingKey {
        case songID = "song_id"
        case title
        case artist
        case folders
        case favorite
        case allowDelete = "allow_delete"
    }

    public init(from decoder: any Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        songID = try values.decode(Int.self, forKey: .songID)
        title = try values.decode(String.self, forKey: .title)
        artist = try values.decode(String.self, forKey: .artist)
        folders = try values.decodeIfPresent([PickerFolder].self, forKey: .folders) ?? []
        favorite = try values.decode(Bool.self, forKey: .favorite)
        allowDelete = try values.decode(Bool.self, forKey: .allowDelete)
    }
}

/// FolderCode is one favorites folder as a code another device can read.
public struct FolderCode: Codable, Hashable, Sendable {
    public var folder: FavoritesFolder
    /// `code` is the digits. Typing them in works where a camera does not.
    public var code: String
    /// `tooDense` marks a folder whose code is valid but larger than a QR code can hold, at somewhere over a
    /// thousand songs.
    public var tooDense: Bool
    /// `qr` is the code as a picture, one string of 0 and 1 for each row, 1 being dark. Leave four light
    /// modules around it: a reader needs them. It is empty when the code is too dense.
    public var qr: [String]
    /// `problem` is why there is no code, such as an empty folder, or nil.
    public var problem: SessionError?

    public init(
        folder: FavoritesFolder = FavoritesFolder(),
        code: String = "",
        tooDense: Bool = false,
        qr: [String] = [],
        problem: SessionError? = nil
    ) {
        self.folder = folder
        self.code = code
        self.tooDense = tooDense
        self.qr = qr
        self.problem = problem
    }

    enum CodingKeys: String, CodingKey {
        case folder
        case code
        case tooDense = "too_dense"
        case qr
        case problem
    }

    public init(from decoder: any Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        folder = try values.decode(FavoritesFolder.self, forKey: .folder)
        code = try values.decode(String.self, forKey: .code)
        tooDense = try values.decode(Bool.self, forKey: .tooDense)
        qr = try values.decodeIfPresent([String].self, forKey: .qr) ?? []
        problem = try values.decodeIfPresent(SessionError.self, forKey: .problem)
    }
}

/// HostAction is one of the host's actions.
public enum HostAction: RawRepresentable, Codable, Hashable, Sendable {
    /// These answer a waiting request, by its id.
    case accept
    case acceptNext
    case decline
    /// `HostAction.open` and `HostAction.close` are for requests from phones.
    case open
    case close
    /// `HostAction.addSinger` adds a singer without a phone, whose name is the value.
    /// `HostAction.removeSinger` takes one out, by the id.
    case addSinger
    case removeSinger
    /// `HostAction.reset` starts a new evening.
    case reset
    /// Nothing was said: an empty text in Go.
    case unset
    /// A value that this app does not know.
    case unknown(String)

    public init(rawValue: String) {
        switch rawValue {
        case "accept": self = .accept
        case "accept-next": self = .acceptNext
        case "decline": self = .decline
        case "open": self = .open
        case "close": self = .close
        case "add-singer": self = .addSinger
        case "remove-singer": self = .removeSinger
        case "reset": self = .reset
        case "": self = .unset
        default: self = .unknown(rawValue)
        }
    }

    public var rawValue: String {
        switch self {
        case .accept: "accept"
        case .acceptNext: "accept-next"
        case .decline: "decline"
        case .open: "open"
        case .close: "close"
        case .addSinger: "add-singer"
        case .removeSinger: "remove-singer"
        case .reset: "reset"
        case .unset: ""
        case .unknown(let value): value
        }
    }
}

/// Language is a language of the app.
public struct Language: Codable, Hashable, Sendable {
    /// `tag` is for `setLanguage`, such as "pt-BR". `name` is the language's name in itself.
    public var tag: String
    public var name: String

    public init(
        tag: String = "",
        name: String = ""
    ) {
        self.tag = tag
        self.name = name
    }

    enum CodingKeys: String, CodingKey {
        case tag
        case name
    }
}

/// Merged is what adding a code to a folder did: what arrived, what was already here, and what this device
/// cannot show.
public struct Merged: Codable, Hashable, Sendable {
    public var folder: String
    public var folderID: Int
    public var scanned: Int
    public var added: Int
    public var already: Int
    /// `unknown` counts ids this song list does not carry. They are deliberately not stored: folder counts
    /// come from the favorites database while the listing is filtered through the song list, so keeping an id
    /// nothing can display would make a folder claim more songs than it shows.
    public var unknown: Int
    /// `text` says what was added, and `unknownText` what was left out, if anything.
    public var text: String
    public var unknownText: String

    public init(
        folder: String = "",
        folderID: Int = 0,
        scanned: Int = 0,
        added: Int = 0,
        already: Int = 0,
        unknown: Int = 0,
        text: String = "",
        unknownText: String = ""
    ) {
        self.folder = folder
        self.folderID = folderID
        self.scanned = scanned
        self.added = added
        self.already = already
        self.unknown = unknown
        self.text = text
        self.unknownText = unknownText
    }

    enum CodingKeys: String, CodingKey {
        case folder
        case folderID = "folder_id"
        case scanned
        case added
        case already
        case unknown
        case text
        case unknownText = "unknown_text"
    }
}

/// Mixer is a mixer control with steps.
public enum Mixer: RawRepresentable, Codable, Hashable, Sendable {
    case key
    case tempo
    case volume
    case mic
    /// `Mixer.reverb` is the echo.
    case reverb
    /// Nothing was said: an empty text in Go.
    case unset
    /// A value that this app does not know.
    case unknown(String)

    public init(rawValue: String) {
        switch rawValue {
        case "key": self = .key
        case "tempo": self = .tempo
        case "volume": self = .volume
        case "mic": self = .mic
        case "reverb": self = .reverb
        case "": self = .unset
        default: self = .unknown(rawValue)
        }
    }

    public var rawValue: String {
        switch self {
        case .key: "key"
        case .tempo: "tempo"
        case .volume: "volume"
        case .mic: "mic"
        case .reverb: "reverb"
        case .unset: ""
        case .unknown(let value): value
        }
    }
}

/// Mode is what the Songs screen lists.
public enum Mode: RawRepresentable, Codable, Hashable, Sendable {
    case songs
    case artists
    /// `Mode.favorites` lists folders, and opening one lists its songs, as opening an artist does.
    case favorites
    /// Nothing was said: an empty text in Go.
    case unset
    /// A value that this app does not know.
    case unknown(String)

    public init(rawValue: String) {
        switch rawValue {
        case "songs": self = .songs
        case "artists": self = .artists
        case "favorites": self = .favorites
        case "": self = .unset
        default: self = .unknown(rawValue)
        }
    }

    public var rawValue: String {
        switch self {
        case .songs: "songs"
        case .artists: "artists"
        case .favorites: "favorites"
        case .unset: ""
        case .unknown(let value): value
        }
    }
}

/// MySongRequest is one of this phone's requests, with what the song list knows of the song.
public struct MySongRequest: Codable, Hashable, Sendable {
    public var id: String
    public var songID: String
    /// `state` is "waiting", "queued", "played", "declined" or "withdrawn".
    public var state: String
    /// `position` is the place in the queue, from 1, or 0 when not queued.
    public var position: Int
    /// `title` is empty for a song the song list does not know. `name` is the title, or the number in its
    /// place.
    public var title: String
    public var name: String
    public var artist: String
    /// `stateText` is `state` in words.
    public var stateText: String
    /// `canWithdraw` reports whether the song can still be taken back.
    public var canWithdraw: Bool
    /// `favoriteID` is `songID` as a number, for the favorites star; zero when the id is not a number, and
    /// then the star is left out.
    public var favoriteID: Int
    /// `favorite` reports whether the song is filed in any favorites folder.
    public var favorite: Bool

    public init(
        id: String = "",
        songID: String = "",
        state: String = "",
        position: Int = 0,
        title: String = "",
        name: String = "",
        artist: String = "",
        stateText: String = "",
        canWithdraw: Bool = false,
        favoriteID: Int = 0,
        favorite: Bool = false
    ) {
        self.id = id
        self.songID = songID
        self.state = state
        self.position = position
        self.title = title
        self.name = name
        self.artist = artist
        self.stateText = stateText
        self.canWithdraw = canWithdraw
        self.favoriteID = favoriteID
        self.favorite = favorite
    }

    enum CodingKeys: String, CodingKey {
        case id
        case songID = "song_id"
        case state
        case position
        case title
        case name
        case artist
        case stateText = "state_text"
        case canWithdraw = "can_withdraw"
        case favoriteID = "favorite_id"
        case favorite
    }
}

/// MySongs is this phone's singer at a queue manager, and their requests.
public struct MySongs: Codable, Hashable, Sendable {
    /// `name` is empty until the singer is named.
    public var name: String
    /// `accepting` is false while the host has closed requests.
    public var accepting: Bool
    public var requests: [MySongRequest]
    /// `problem` is why the rest could not be read, or nil.
    public var problem: SessionError?

    public init(
        name: String = "",
        accepting: Bool = false,
        requests: [MySongRequest] = [],
        problem: SessionError? = nil
    ) {
        self.name = name
        self.accepting = accepting
        self.requests = requests
        self.problem = problem
    }

    enum CodingKeys: String, CodingKey {
        case name
        case accepting
        case requests
        case problem
    }

    public init(from decoder: any Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        name = try values.decode(String.self, forKey: .name)
        accepting = try values.decode(Bool.self, forKey: .accepting)
        requests = try values.decodeIfPresent([MySongRequest].self, forKey: .requests) ?? []
        problem = try values.decodeIfPresent(SessionError.self, forKey: .problem)
    }
}

/// Now is what the Now screen shows.
public struct Now: Codable, Hashable, Sendable {
    public var online: Bool
    /// `hasSong` is false while nothing plays; `next` may still name a song.
    public var hasSong: Bool
    public var title: String
    public var artist: String
    public var songID: String
    /// `position` is how far into the song it is, as "1:05", and `seconds` the same as a number.
    public var position: String
    public var seconds: Int
    public var next: String
    public var key: Int
    public var tempo: Int
    /// The volumes are below zero while the machine has not told them.
    public var volume: Int
    public var mic: Int
    public var echo: Int
    public var lyrics: [String]
    public var caps: Capabilities
    /// `favoriteID` is `songID` as a number, for the favorites star; zero when the song has no usable id, and
    /// then the star is left out.
    public var favoriteID: Int
    /// `favorite` reports whether the song is filed in any favorites folder.
    public var favorite: Bool

    public init(
        online: Bool = false,
        hasSong: Bool = false,
        title: String = "",
        artist: String = "",
        songID: String = "",
        position: String = "",
        seconds: Int = 0,
        next: String = "",
        key: Int = 0,
        tempo: Int = 0,
        volume: Int = 0,
        mic: Int = 0,
        echo: Int = 0,
        lyrics: [String] = [],
        caps: Capabilities = Capabilities(),
        favoriteID: Int = 0,
        favorite: Bool = false
    ) {
        self.online = online
        self.hasSong = hasSong
        self.title = title
        self.artist = artist
        self.songID = songID
        self.position = position
        self.seconds = seconds
        self.next = next
        self.key = key
        self.tempo = tempo
        self.volume = volume
        self.mic = mic
        self.echo = echo
        self.lyrics = lyrics
        self.caps = caps
        self.favoriteID = favoriteID
        self.favorite = favorite
    }

    enum CodingKeys: String, CodingKey {
        case online
        case hasSong = "has_song"
        case title
        case artist
        case songID = "song_id"
        case position
        case seconds
        case next
        case key
        case tempo
        case volume
        case mic
        case echo
        case lyrics
        case caps
        case favoriteID = "favorite_id"
        case favorite
    }

    public init(from decoder: any Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        online = try values.decode(Bool.self, forKey: .online)
        hasSong = try values.decode(Bool.self, forKey: .hasSong)
        title = try values.decode(String.self, forKey: .title)
        artist = try values.decode(String.self, forKey: .artist)
        songID = try values.decode(String.self, forKey: .songID)
        position = try values.decode(String.self, forKey: .position)
        seconds = try values.decode(Int.self, forKey: .seconds)
        next = try values.decode(String.self, forKey: .next)
        key = try values.decode(Int.self, forKey: .key)
        tempo = try values.decode(Int.self, forKey: .tempo)
        volume = try values.decode(Int.self, forKey: .volume)
        mic = try values.decode(Int.self, forKey: .mic)
        echo = try values.decode(Int.self, forKey: .echo)
        lyrics = try values.decodeIfPresent([String].self, forKey: .lyrics) ?? []
        caps = try values.decode(Capabilities.self, forKey: .caps)
        favoriteID = try values.decode(Int.self, forKey: .favoriteID)
        favorite = try values.decode(Bool.self, forKey: .favorite)
    }
}

/// PickerFolder is one folder of the picker.
public struct PickerFolder: Codable, Hashable, Sendable {
    public var id: Int
    public var name: String
    public var songs: Int
    /// `in` reports whether the song is filed in it, so a tap files it or takes it out.
    public var `in`: Bool

    public init(
        id: Int = 0,
        name: String = "",
        songs: Int = 0,
        `in`: Bool = false
    ) {
        self.id = id
        self.name = name
        self.songs = songs
        self.`in` = `in`
    }

    enum CodingKeys: String, CodingKey {
        case id
        case name
        case songs
        case `in`
    }
}

/// Place is where somebody left the song list.
public struct Place: Codable, Hashable, Sendable {
    /// `request` reads the list again, from its first row.
    public var request: BrowseRequest
    /// `row` is the first row that was on the screen. Zero after two hours.
    public var row: Int
    /// `songText` is the search among songs and artists, and `favoritesText` the one among the favorites. The
    /// one that is not in `request` waits for its list.
    public var songText: String
    public var favoritesText: String

    public init(
        request: BrowseRequest = BrowseRequest(),
        row: Int = 0,
        songText: String = "",
        favoritesText: String = ""
    ) {
        self.request = request
        self.row = row
        self.songText = songText
        self.favoritesText = favoritesText
    }

    enum CodingKeys: String, CodingKey {
        case request
        case row
        case songText = "song_text"
        case favoritesText = "favorites_text"
    }
}

/// Preferences is what the person chose in the app.
public struct Preferences: Codable, Hashable, Sendable {
    /// `language` is the chosen language's tag, or empty while the app follows the device. `speaks` is the
    /// one in use.
    public var language: String
    public var speaks: String
    /// `languages` are the ones to choose from.
    public var languages: [Language]
    /// `address` is the machine's address typed in the app, or empty while the app searches for it.
    public var address: String
    /// `showActions` shows the buttons that play a song next or at once. It is off at each start.
    public var showActions: Bool

    public init(
        language: String = "",
        speaks: String = "",
        languages: [Language] = [],
        address: String = "",
        showActions: Bool = false
    ) {
        self.language = language
        self.speaks = speaks
        self.languages = languages
        self.address = address
        self.showActions = showActions
    }

    enum CodingKeys: String, CodingKey {
        case language
        case speaks
        case languages
        case address
        case showActions = "show_actions"
    }

    public init(from decoder: any Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        language = try values.decode(String.self, forKey: .language)
        speaks = try values.decode(String.self, forKey: .speaks)
        languages = try values.decodeIfPresent([Language].self, forKey: .languages) ?? []
        address = try values.decode(String.self, forKey: .address)
        showActions = try values.decode(Bool.self, forKey: .showActions)
    }
}

/// QueueList is the queue as a screen shows it.
public struct QueueList: Codable, Hashable, Sendable {
    /// `entries` may be only the first of them; `total` counts them all.
    public var entries: [QueuedSong]
    public var total: Int
    /// `countText` is `total` in words.
    public var countText: String
    /// `offline` is true when there is no machine to ask for the list.
    public var offline: Bool
    /// `pending` is true while no list has arrived yet, so a screen can say it is loading rather than claim
    /// the queue is empty.
    public var pending: Bool
    public var caps: Capabilities

    public init(
        entries: [QueuedSong] = [],
        total: Int = 0,
        countText: String = "",
        offline: Bool = false,
        pending: Bool = false,
        caps: Capabilities = Capabilities()
    ) {
        self.entries = entries
        self.total = total
        self.countText = countText
        self.offline = offline
        self.pending = pending
        self.caps = caps
    }

    enum CodingKeys: String, CodingKey {
        case entries
        case total
        case countText = "count_text"
        case offline
        case pending
        case caps
    }

    public init(from decoder: any Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        entries = try values.decodeIfPresent([QueuedSong].self, forKey: .entries) ?? []
        total = try values.decode(Int.self, forKey: .total)
        countText = try values.decode(String.self, forKey: .countText)
        offline = try values.decode(Bool.self, forKey: .offline)
        pending = try values.decode(Bool.self, forKey: .pending)
        caps = try values.decode(Capabilities.self, forKey: .caps)
    }
}

/// QueuedSong is one entry of the queue.
public struct QueuedSong: Codable, Hashable, Sendable {
    /// `position` counts from 1.
    public var position: Int
    /// `entryID` is what EntryAction takes.
    public var entryID: String
    public var songID: String
    /// `title` is empty for a song the song list does not know. `name` is the title, or the number in its
    /// place.
    public var title: String
    public var name: String
    public var artist: String
    /// `by` names who reserved it.
    public var by: String
    /// `favoriteID` is `songID` as a number, for the favorites star; zero when the id is not a number, and
    /// then the star is left out.
    public var favoriteID: Int
    /// `favorite` reports whether the song is filed in any favorites folder.
    public var favorite: Bool

    public init(
        position: Int = 0,
        entryID: String = "",
        songID: String = "",
        title: String = "",
        name: String = "",
        artist: String = "",
        by: String = "",
        favoriteID: Int = 0,
        favorite: Bool = false
    ) {
        self.position = position
        self.entryID = entryID
        self.songID = songID
        self.title = title
        self.name = name
        self.artist = artist
        self.by = by
        self.favoriteID = favoriteID
        self.favorite = favorite
    }

    enum CodingKeys: String, CodingKey {
        case position
        case entryID = "entry_id"
        case songID = "song_id"
        case title
        case name
        case artist
        case by
        case favoriteID = "favorite_id"
        case favorite
    }
}

/// ReadCode is what a folder code from another device holds. Nothing is written until `mergeCode`.
public struct ReadCode: Codable, Hashable, Sendable {
    /// `code` is the code that was read, to hand to `mergeCode`.
    public var code: String
    /// `name` is the folder it came from. Showing it is how somebody notices that they have read the wrong
    /// one.
    public var name: String
    public var songs: Int
    public var countText: String
    /// `folders` are this device's folders, to choose where the songs go. `folderID` is the one with the same
    /// name, or zero; `newName` is then a new folder to offer.
    public var folders: [Folder]
    public var folderID: Int
    public var newName: String

    public init(
        code: String = "",
        name: String = "",
        songs: Int = 0,
        countText: String = "",
        folders: [Folder] = [],
        folderID: Int = 0,
        newName: String = ""
    ) {
        self.code = code
        self.name = name
        self.songs = songs
        self.countText = countText
        self.folders = folders
        self.folderID = folderID
        self.newName = newName
    }

    enum CodingKeys: String, CodingKey {
        case code
        case name
        case songs
        case countText = "count_text"
        case folders
        case folderID = "folder_id"
        case newName = "new_name"
    }

    public init(from decoder: any Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        code = try values.decode(String.self, forKey: .code)
        name = try values.decode(String.self, forKey: .name)
        songs = try values.decode(Int.self, forKey: .songs)
        countText = try values.decode(String.self, forKey: .countText)
        folders = try values.decodeIfPresent([Folder].self, forKey: .folders) ?? []
        folderID = try values.decode(Int.self, forKey: .folderID)
        newName = try values.decode(String.self, forKey: .newName)
    }
}

/// Reason is why the karaoke machine is not available.
public enum Reason: RawRepresentable, Codable, Hashable, Sendable {
    case busy
    case unreachable
    /// `Reason.away`: the queue manager answers, but the unit is not connected to it.
    case away
    case queueManager
    /// `Reason.searching` and `Reason.searchingQueue`: nothing has been found yet, a unit or a queue manager.
    case searching
    case searchingQueue
    /// Nothing was said: an empty text in Go.
    case unset
    /// A value that this app does not know.
    case unknown(String)

    public init(rawValue: String) {
        switch rawValue {
        case "busy": self = .busy
        case "unreachable": self = .unreachable
        case "away": self = .away
        case "queue-manager": self = .queueManager
        case "searching": self = .searching
        case "searching-queue": self = .searchingQueue
        case "": self = .unset
        default: self = .unknown(rawValue)
        }
    }

    public var rawValue: String {
        switch self {
        case .busy: "busy"
        case .unreachable: "unreachable"
        case .away: "away"
        case .queueManager: "queue-manager"
        case .searching: "searching"
        case .searchingQueue: "searching-queue"
        case .unset: ""
        case .unknown(let value): value
        }
    }
}

/// Received is what the other app sent, to ask before adding it. One field is set.
public struct Received: Codable, Hashable, Sendable {
    /// `folder` is for `mergeCode`, with its Code.
    public var folder: ReadCode?
    /// `backup` is for `restoreBackup`, with the Data of the transfer.
    public var backup: BackupRead?

    public init(
        folder: ReadCode? = nil,
        backup: BackupRead? = nil
    ) {
        self.folder = folder
        self.backup = backup
    }

    enum CodingKeys: String, CodingKey {
        case folder
        case backup
    }
}

/// Restored is what restoring a backup did.
public struct Restored: Codable, Hashable, Sendable {
    /// `folders` is how many the file held, `created` how many of those were not here.
    public var folders: Int
    public var created: Int
    /// `read` is the songs in the file; `added`, `already` and `unknown` split what became of them, as in
    /// Merged.
    public var read: Int
    public var added: Int
    public var already: Int
    public var unknown: Int
    /// `text` says what was added, `detail` what was read, and `unknownText` what was left out, if anything.
    public var text: String
    public var detail: String
    public var unknownText: String

    public init(
        folders: Int = 0,
        created: Int = 0,
        read: Int = 0,
        added: Int = 0,
        already: Int = 0,
        unknown: Int = 0,
        text: String = "",
        detail: String = "",
        unknownText: String = ""
    ) {
        self.folders = folders
        self.created = created
        self.read = read
        self.added = added
        self.already = already
        self.unknown = unknown
        self.text = text
        self.detail = detail
        self.unknownText = unknownText
    }

    enum CodingKeys: String, CodingKey {
        case folders
        case created
        case read
        case added
        case already
        case unknown
        case text
        case detail
        case unknownText = "unknown_text"
    }
}

/// Said is a sentence to show for a moment, such as a toast.
public struct Said: Codable, Hashable, Sendable {
    public var tone: Tone
    public var text: String

    public init(
        tone: Tone = .unset,
        text: String = ""
    ) {
        self.tone = tone
        self.text = text
    }

    enum CodingKeys: String, CodingKey {
        case tone
        case text
    }
}

/// `SessionError` is a failure as an app gets it: a code to act on and the sentence to show.
public struct SessionError: Error, Codable, Hashable, Sendable {
    public var code: Code
    public var said: String

    public init(
        code: Code = .unset,
        said: String = ""
    ) {
        self.code = code
        self.said = said
    }

    enum CodingKeys: String, CodingKey {
        case code
        case said
    }
}

/// `SessionOptions` says which app to open, and what only the platform knows.
public struct SessionOptions: Codable, Hashable, Sendable {
    /// `backend` is BackendUnit, the default, or BackendQueue. It is fixed when an app is built, and never
    /// the person's choice.
    public var backend: String
    /// `dir` is the app's data folder. It is made when it is not there. Two sessions never share one.
    public var dir: String
    /// `languages` are the device's, best first, such as "pt-BR".
    public var languages: [String]
    /// `name` is what the unit shows beside songs queued here, such as the phone's model. Empty means the
    /// host name.
    public var name: String
    /// `address` is where the machine is, for a developer. The app searches when it is empty, and an address
    /// typed in the app wins.
    public var address: String
    /// `sweep` searches by trying every address of the local networks. iOS needs it, and so does the queue
    /// app on Android. `networks` are the ones to try, each this device's address and prefix, where Go cannot
    /// list them.
    public var sweep: Bool
    public var networks: [String]
    /// `updateCheck` looks for a newer version once a day. It does nothing in a build for an app store, nor
    /// on iOS. `dns` lists the DNS servers for it, as IP addresses, where Go cannot find the system's.
    public var updateCheck: Bool
    public var dns: [String]
    /// `allowFolderDelete` lets the app delete a folder with its songs.
    public var allowFolderDelete: Bool
    /// `verbose` logs more, and with addresses in it. It is for a developer. Package ports/native makes the
    /// Logger by it.
    public var verbose: Bool
    /// `timeZone` is the name of the device's time zone, and `timeZoneOffset` its seconds east of UTC, for a
    /// phone, where Go finds neither. They are set for the whole program. An empty name changes nothing; see
    /// LocalZone.
    public var timeZone: String
    public var timeZoneOffset: Int

    public init(
        backend: String = "",
        dir: String = "",
        languages: [String] = [],
        name: String = "",
        address: String = "",
        sweep: Bool = false,
        networks: [String] = [],
        updateCheck: Bool = false,
        dns: [String] = [],
        allowFolderDelete: Bool = false,
        verbose: Bool = false,
        timeZone: String = "",
        timeZoneOffset: Int = 0
    ) {
        self.backend = backend
        self.dir = dir
        self.languages = languages
        self.name = name
        self.address = address
        self.sweep = sweep
        self.networks = networks
        self.updateCheck = updateCheck
        self.dns = dns
        self.allowFolderDelete = allowFolderDelete
        self.verbose = verbose
        self.timeZone = timeZone
        self.timeZoneOffset = timeZoneOffset
    }

    enum CodingKeys: String, CodingKey {
        case backend
        case dir
        case languages
        case name
        case address
        case sweep
        case networks
        case updateCheck = "update_check"
        case dns
        case allowFolderDelete = "allow_folder_delete"
        case verbose
        case timeZone = "time_zone"
        case timeZoneOffset = "time_zone_offset"
    }

    public init(from decoder: any Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        backend = try values.decode(String.self, forKey: .backend)
        dir = try values.decode(String.self, forKey: .dir)
        languages = try values.decodeIfPresent([String].self, forKey: .languages) ?? []
        name = try values.decode(String.self, forKey: .name)
        address = try values.decode(String.self, forKey: .address)
        sweep = try values.decode(Bool.self, forKey: .sweep)
        networks = try values.decodeIfPresent([String].self, forKey: .networks) ?? []
        updateCheck = try values.decode(Bool.self, forKey: .updateCheck)
        dns = try values.decodeIfPresent([String].self, forKey: .dns) ?? []
        allowFolderDelete = try values.decode(Bool.self, forKey: .allowFolderDelete)
        verbose = try values.decode(Bool.self, forKey: .verbose)
        timeZone = try values.decode(String.self, forKey: .timeZone)
        timeZoneOffset = try values.decode(Int.self, forKey: .timeZoneOffset)
    }
}

/// `SettingsState` is what the Settings screen shows, apart from the queue manager's part, which is Access.
public struct SettingsState: Codable, Hashable, Sendable {
    /// `hasName` offers the name the unit shows beside songs queued from here. Only the unit has one.
    public var hasName: Bool
    public var name: String
    /// `hasMachine` shows `machine`, which says where the karaoke machine is and whether the session is up.
    /// Only the unit has one; Access shows the queue manager's.
    public var hasMachine: Bool
    public var machine: String
    /// `songs` describes the song list, and `hasSongs` says whether there is one.
    public var hasSongs: Bool
    public var songs: CatalogInfo
    public var songsText: String
    /// `savesSongs` offers to save a copy of the song list.
    public var savesSongs: Bool
    /// `hasAccess` offers Access.
    public var hasAccess: Bool
    /// `updates` is the check for newer versions, or nil in a copy without one.
    public var updates: UpdateSettings?
    /// `privacy` is the address of the privacy policy.
    public var privacy: String

    public init(
        hasName: Bool = false,
        name: String = "",
        hasMachine: Bool = false,
        machine: String = "",
        hasSongs: Bool = false,
        songs: CatalogInfo = CatalogInfo(),
        songsText: String = "",
        savesSongs: Bool = false,
        hasAccess: Bool = false,
        updates: UpdateSettings? = nil,
        privacy: String = ""
    ) {
        self.hasName = hasName
        self.name = name
        self.hasMachine = hasMachine
        self.machine = machine
        self.hasSongs = hasSongs
        self.songs = songs
        self.songsText = songsText
        self.savesSongs = savesSongs
        self.hasAccess = hasAccess
        self.updates = updates
        self.privacy = privacy
    }

    enum CodingKeys: String, CodingKey {
        case hasName = "has_name"
        case name
        case hasMachine = "has_machine"
        case machine
        case hasSongs = "has_songs"
        case songs
        case songsText = "songs_text"
        case savesSongs = "saves_songs"
        case hasAccess = "has_access"
        case updates
        case privacy
    }
}

/// Song is one row of a song list.
public struct Song: Codable, Hashable, Sendable {
    public var id: Int
    public var title: String
    public var artist: String
    public var language: String
    public var languageID: Int
    /// `favorite` reports whether the song is in any favorites folder.
    public var favorite: Bool

    public init(
        id: Int = 0,
        title: String = "",
        artist: String = "",
        language: String = "",
        languageID: Int = 0,
        favorite: Bool = false
    ) {
        self.id = id
        self.title = title
        self.artist = artist
        self.language = language
        self.languageID = languageID
        self.favorite = favorite
    }

    enum CodingKeys: String, CodingKey {
        case id
        case title
        case artist
        case language
        case languageID = "language_id"
        case favorite
    }
}

/// SongAction is one of a song's buttons.
public enum SongAction: RawRepresentable, Codable, Hashable, Sendable {
    /// `SongAction.reserve` puts the song at the end of the queue, and `SongAction.reserveTop` at its start.
    /// `SongAction.play` plays it at once, and `SongAction.remove` takes it out of the queue.
    case reserve
    case reserveTop
    case play
    case remove
    /// `SongAction.request` asks the queue manager for the song, for this phone's singer.
    case request
    /// Nothing was said: an empty text in Go.
    case unset
    /// A value that this app does not know.
    case unknown(String)

    public init(rawValue: String) {
        switch rawValue {
        case "reserve": self = .reserve
        case "reserve-top": self = .reserveTop
        case "play": self = .play
        case "remove": self = .remove
        case "request": self = .request
        case "": self = .unset
        default: self = .unknown(rawValue)
        }
    }

    public var rawValue: String {
        switch self {
        case .reserve: "reserve"
        case .reserveTop: "reserve-top"
        case .play: "play"
        case .remove: "remove"
        case .request: "request"
        case .unset: ""
        case .unknown(let value): value
        }
    }
}

/// SongDone is what queueing, playing or removing a song came to.
public struct SongDone: Codable, Hashable, Sendable {
    public var action: String
    public var songID: String
    /// `acknowledged` is false when the machine did not confirm the command.
    public var acknowledged: Bool
    /// `label` is one or two words for the song's own row, and `said` the sentence.
    public var label: String
    public var said: Said

    public init(
        action: String = "",
        songID: String = "",
        acknowledged: Bool = false,
        label: String = "",
        said: Said = Said()
    ) {
        self.action = action
        self.songID = songID
        self.acknowledged = acknowledged
        self.label = label
        self.said = said
    }

    enum CodingKeys: String, CodingKey {
        case action
        case songID = "song_id"
        case acknowledged
        case label
        case said
    }
}

/// SongList is how far the song list is.
public struct SongList: Codable, Hashable, Sendable {
    /// `ready` is set while there is one, with `songs` songs. A screen reads its rows again when it becomes
    /// set.
    public var ready: Bool
    public var songs: Int
    public var songsText: String
    /// `demo` is set for the demo's own song list. A screen that holds rows of the other one drops them.
    public var demo: Bool
    /// `text` says, while there is none, that it arrives or where it comes from.
    public var text: String
    /// `downloading` is set while it arrives. `have` and `total` are the bytes so far and in all. `total` and
    /// `percent` are zero while nobody knows how many.
    public var downloading: Bool
    public var have: Int
    public var total: Int
    public var percent: Int
    /// `canImport` offers to take one from a file.
    public var canImport: Bool
    /// `problem` is why the last download failed, or nil.
    public var problem: SessionError?

    public init(
        ready: Bool = false,
        songs: Int = 0,
        songsText: String = "",
        demo: Bool = false,
        text: String = "",
        downloading: Bool = false,
        have: Int = 0,
        total: Int = 0,
        percent: Int = 0,
        canImport: Bool = false,
        problem: SessionError? = nil
    ) {
        self.ready = ready
        self.songs = songs
        self.songsText = songsText
        self.demo = demo
        self.text = text
        self.downloading = downloading
        self.have = have
        self.total = total
        self.percent = percent
        self.canImport = canImport
        self.problem = problem
    }

    enum CodingKeys: String, CodingKey {
        case ready
        case songs
        case songsText = "songs_text"
        case demo
        case text
        case downloading
        case have
        case total
        case percent
        case canImport = "can_import"
        case problem
    }
}

/// Tone is how a sentence is meant.
public enum Tone: RawRepresentable, Codable, Hashable, Sendable {
    case info
    case good
    case warn
    case bad
    /// Nothing was said: an empty text in Go.
    case unset
    /// A value that this app does not know.
    case unknown(String)

    public init(rawValue: String) {
        switch rawValue {
        case "info": self = .info
        case "good": self = .good
        case "warn": self = .warn
        case "bad": self = .bad
        case "": self = .unset
        default: self = .unknown(rawValue)
        }
    }

    public var rawValue: String {
        switch self {
        case .info: "info"
        case .good: "good"
        case .warn: "warn"
        case .bad: "bad"
        case .unset: ""
        case .unknown(let value): value
        }
    }
}

/// Transfer is favorites on their way between CK Karaoke and CK Queue Remote on one phone. The phone app
/// carries it. Both apps keep separate favorites, and the one that receives asks before it adds anything.
public struct Transfer: Codable, Hashable, Sendable {
    /// `kind` is TransferFolder, whose `data` is a folder code, or TransferBackup, whose `data` is a backup
    /// file.
    public var kind: String
    public var data: String

    public init(
        kind: String = "",
        data: String = ""
    ) {
        self.kind = kind
        self.data = data
    }

    enum CodingKeys: String, CodingKey {
        case kind
        case data
    }
}

/// Something that changed. Each holds the whole of it: a screen replaces what it had. Updates of different
/// kinds come in no fixed order.
public enum Update: Decodable, Hashable, Sendable {
    case app(AppState)
    case connection(Connection)
    case now(Now)
    case queue(QueueList)
    case songList(SongList)
    /// MySongs, Evening and Access are told only while the app has those screens; see AppState.
    case mySongs(MySongs)
    case evening(Evening)
    case access(Access)
    /// UpdateNotice has no Version when there is nothing to show.
    case updateNotice(UpdateNotice)
    case preferences(Preferences)
    /// Notice is a sentence to show for a moment.
    case notice(Said)
    /// A kind that this app does not know.
    case unknown(String)

    enum CodingKeys: String, CodingKey {
        case kind
        case app
        case connection
        case now
        case queue
        case songList = "song_list"
        case mySongs = "my_songs"
        case evening
        case access
        case updateNotice = "update_notice"
        case preferences
        case notice
    }

    public init(from decoder: any Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        switch try values.decode(String.self, forKey: .kind) {
        case "app": self = .app(try values.decode(AppState.self, forKey: .app))
        case "connection": self = .connection(try values.decode(Connection.self, forKey: .connection))
        case "now": self = .now(try values.decode(Now.self, forKey: .now))
        case "queue": self = .queue(try values.decode(QueueList.self, forKey: .queue))
        case "song_list": self = .songList(try values.decode(SongList.self, forKey: .songList))
        case "my_songs": self = .mySongs(try values.decode(MySongs.self, forKey: .mySongs))
        case "evening": self = .evening(try values.decode(Evening.self, forKey: .evening))
        case "access": self = .access(try values.decode(Access.self, forKey: .access))
        case "update_notice": self = .updateNotice(try values.decode(UpdateNotice.self, forKey: .updateNotice))
        case "preferences": self = .preferences(try values.decode(Preferences.self, forKey: .preferences))
        case "notice": self = .notice(try values.decode(Said.self, forKey: .notice))
        case let other: self = .unknown(other)
        }
    }
}

/// UpdateNotice tells about a newer version of the app.
public struct UpdateNotice: Codable, Hashable, Sendable {
    public var app: String
    /// `version` is the newer one, or empty when there is nothing to tell.
    public var version: String
    /// `said` is the sentence.
    public var said: String
    /// `link` is the download for this system when `download` is true, or else the release page. `notes` is
    /// the release page.
    public var link: String
    public var download: Bool
    public var notes: String

    public init(
        app: String = "",
        version: String = "",
        said: String = "",
        link: String = "",
        download: Bool = false,
        notes: String = ""
    ) {
        self.app = app
        self.version = version
        self.said = said
        self.link = link
        self.download = download
        self.notes = notes
    }

    enum CodingKeys: String, CodingKey {
        case app
        case version
        case said
        case link
        case download
        case notes
    }
}

/// UpdateSettings is the switch of the check for newer versions.
public struct UpdateSettings: Codable, Hashable, Sendable {
    /// `version` is the running one.
    public var version: String
    public var enabled: Bool
    /// `newer` is the version that is out, or empty.
    public var newer: String
    /// `checked` and `failed` report a check the user just asked for.
    public var checked: Bool
    public var failed: Bool
    /// `said` is the outcome of that check, or that a newer version is out.
    public var said: String

    public init(
        version: String = "",
        enabled: Bool = false,
        newer: String = "",
        checked: Bool = false,
        failed: Bool = false,
        said: String = ""
    ) {
        self.version = version
        self.enabled = enabled
        self.newer = newer
        self.checked = checked
        self.failed = failed
        self.said = said
    }

    enum CodingKeys: String, CodingKey {
        case version
        case enabled
        case newer
        case checked
        case failed
        case said
    }
}

/// WaitingSong is a request waiting for the host.
public struct WaitingSong: Codable, Hashable, Sendable {
    public var id: String
    public var songID: String
    public var singer: String
    /// `title` is empty for a song the song list does not know. `name` is the title, or the number in its
    /// place.
    public var title: String
    public var name: String
    public var artist: String

    public init(
        id: String = "",
        songID: String = "",
        singer: String = "",
        title: String = "",
        name: String = "",
        artist: String = ""
    ) {
        self.id = id
        self.songID = songID
        self.singer = singer
        self.title = title
        self.name = name
        self.artist = artist
    }

    enum CodingKeys: String, CodingKey {
        case id
        case songID = "song_id"
        case singer
        case title
        case name
        case artist
    }
}

/// `words` is every text of the app in one language, by its English text. A text with values in it is a fmt
/// format string. The steps answer with such sentences complete, so a screen needs only the plain ones from
/// here.
public struct WordTable: Codable, Hashable, Sendable {
    public var language: String
    public var words: [String: String]

    public init(
        language: String = "",
        words: [String: String] = [:]
    ) {
        self.language = language
        self.words = words
    }

    enum CodingKeys: String, CodingKey {
        case language
        case words
    }

    public init(from decoder: any Decoder) throws {
        let values = try decoder.container(keyedBy: CodingKeys.self)
        language = try values.decode(String.self, forKey: .language)
        words = try values.decodeIfPresent([String: String].self, forKey: .words) ?? [:]
    }
}
