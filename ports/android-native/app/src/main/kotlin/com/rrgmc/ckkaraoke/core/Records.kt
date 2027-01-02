// Written by internal/cmd/gennative from the Go types of the packages session and flows. Do not edit it.

package com.rrgmc.ckkaraoke.core

import androidx.compose.runtime.Immutable
import org.json.JSONArray
import org.json.JSONObject

/** Access is the queue manager this app uses, and what it may do there. */
@Immutable
data class Access(
    /** `name` and `address` identify the queue manager. */
    val name: String = "",
    val address: String = "",
    /**
     * `level` is what this app may do there: "view", "request", "queue", "control" or "host". `room` is
     * what everybody may do without a code. The texts say them in words.
     */
    val level: String = "",
    val levelText: String = "",
    val room: String = "",
    val roomText: String = "",
    /** `hasCode` reports a code in use. */
    val hasCode: Boolean = false,
    /** `problem` is why the rest could not be read, or nil. */
    val problem: SessionError? = null,
) {
    internal constructor(json: JSONObject) : this(
        name = json.getString("name"),
        address = json.getString("address"),
        level = json.getString("level"),
        levelText = json.getString("level_text"),
        room = json.getString("room"),
        roomText = json.getString("room_text"),
        hasCode = json.getBoolean("has_code"),
        problem = if (json.isNull("problem")) null else SessionError(json.getJSONObject("problem")),
    )
}

/** AppState is which app this is, and which screens it has now. */
@Immutable
data class AppState(
    val name: String = "",
    val backend: String = "",
    val version: String = "",
    /** `demo` is set while the demo is open, and `offersDemo` when there is one. */
    val demo: Boolean = false,
    val offersDemo: Boolean = false,
    /**
     * `hasMySongs` and `hasAccess` are for an app that asks a queue manager, and `hasHost` for one that
     * holds the host's level there.
     */
    val hasMySongs: Boolean = false,
    val hasAccess: Boolean = false,
    val hasHost: Boolean = false,
    /** `caps` says which buttons the machine has. */
    val caps: Capabilities = Capabilities(),
) {
    internal constructor(json: JSONObject) : this(
        name = json.getString("name"),
        backend = json.getString("backend"),
        version = json.getString("version"),
        demo = json.getBoolean("demo"),
        offersDemo = json.getBoolean("offers_demo"),
        hasMySongs = json.getBoolean("has_my_songs"),
        hasAccess = json.getBoolean("has_access"),
        hasHost = json.getBoolean("has_host"),
        caps = Capabilities(json.getJSONObject("caps")),
    )
}

/** Artist is one row of the artist list. */
@Immutable
data class Artist(
    val id: Int = 0,
    val name: String = "",
    val songs: Int = 0,
    val countText: String = "",
) {
    internal constructor(json: JSONObject) : this(
        id = json.getInt("id"),
        name = json.getString("name"),
        songs = json.getInt("songs"),
        countText = json.getString("count_text"),
    )
}

/** BackupContents is what a backup taken now would hold. */
@Immutable
data class BackupContents(
    /**
     * `folders` leaves out the empty ones, because they are left out of the file: promising four folders
     * and writing three is worse than saying three.
     */
    val folders: List<Folder> = emptyList(),
    val songs: Int = 0,
    /** `text` is "12 songs in 3 folders". */
    val text: String = "",
    /** `filename` is the name to offer for the file. */
    val filename: String = "",
) {
    internal constructor(json: JSONObject) : this(
        folders = json.list("folders") { Folder(getJSONObject(it)) },
        songs = json.getInt("songs"),
        text = json.getString("text"),
        filename = json.getString("filename"),
    )
}

/** BackupFile is a backup to save. */
@Immutable
data class BackupFile(
    val name: String = "",
    val content: String = "",
    val folders: Int = 0,
    val songs: Int = 0,
) {
    internal constructor(json: JSONObject) : this(
        name = json.getString("name"),
        content = json.getString("content"),
        folders = json.getInt("folders"),
        songs = json.getInt("songs"),
    )
}

/** BackupRead is what a backup file holds, to ask before restoring it. */
@Immutable
data class BackupRead(
    val folders: Int = 0,
    val songs: Int = 0,
    val text: String = "",
) {
    internal constructor(json: JSONObject) : this(
        folders = json.getInt("folders"),
        songs = json.getInt("songs"),
        text = json.getString("text"),
    )
}

/**
 * Browse is one part of a list, and the sentences around it. The request in it is what was read: an artist
 * or a folder that is gone is zero again.
 */
@Immutable
data class Browse(
    val mode: Mode = Mode.UNSET,
    /** `text` is what the search box holds. */
    val text: String = "",
    /** `languageId` keeps one language; zero means all of them. */
    val languageId: Int = 0,
    /**
     * `letter` keeps one initial: "A".."Z", or "0" for the titles that start with a digit. Empty is the
     * whole alphabet.
     */
    val letter: String = "",
    /** `artistId` and `folderId` open one artist or one favorites folder. */
    val artistId: Int = 0,
    val folderId: Int = 0,
    /** `offset` is the first row, and `limit` how many; zero means PageSize. */
    val offset: Int = 0,
    val limit: Int = 0,
    /** `title` names the list, and `placeholder` is for its empty search box. */
    val title: String = "",
    val placeholder: String = "",
    /** `countText` is the number of matches. */
    val countText: String = "",
    /** `emptyText` is what to say in place of a list with no rows. */
    val emptyText: String = "",
    /** `languageFilter` and `letterFilter` say which filters this list offers. */
    val languageFilter: Boolean = false,
    val letterFilter: Boolean = false,
    /** `artist` and `folder` are the open ones. */
    val artist: CatalogArtist = CatalogArtist(),
    val folder: FavoritesFolder = FavoritesFolder(),
    val languages: List<CatalogLanguage> = emptyList(),
    /** One of these holds the rows. */
    val songs: List<Song> = emptyList(),
    val artists: List<Artist> = emptyList(),
    val folders: List<Folder> = emptyList(),
    val total: Int = 0,
    val nextOffset: Int = 0,
    val hasMore: Boolean = false,
) {
    internal constructor(json: JSONObject) : this(
        mode = Mode.of(json.getString("mode")),
        text = json.getString("text"),
        languageId = json.getInt("language_id"),
        letter = json.getString("letter"),
        artistId = json.getInt("artist_id"),
        folderId = json.getInt("folder_id"),
        offset = json.getInt("offset"),
        limit = json.getInt("limit"),
        title = json.getString("title"),
        placeholder = json.getString("placeholder"),
        countText = json.getString("count_text"),
        emptyText = json.getString("empty_text"),
        languageFilter = json.getBoolean("language_filter"),
        letterFilter = json.getBoolean("letter_filter"),
        artist = CatalogArtist(json.getJSONObject("artist")),
        folder = FavoritesFolder(json.getJSONObject("folder")),
        languages = json.list("languages") { CatalogLanguage(getJSONObject(it)) },
        songs = json.list("songs") { Song(getJSONObject(it)) },
        artists = json.list("artists") { Artist(getJSONObject(it)) },
        folders = json.list("folders") { Folder(getJSONObject(it)) },
        total = json.getInt("total"),
        nextOffset = json.getInt("next_offset"),
        hasMore = json.getBoolean("has_more"),
    )
}

/** BrowseRequest says which list to read, and which part of it. */
@Immutable
data class BrowseRequest(
    val mode: Mode = Mode.UNSET,
    /** `text` is what the search box holds. */
    val text: String = "",
    /** `languageId` keeps one language; zero means all of them. */
    val languageId: Int = 0,
    /**
     * `letter` keeps one initial: "A".."Z", or "0" for the titles that start with a digit. Empty is the
     * whole alphabet.
     */
    val letter: String = "",
    /** `artistId` and `folderId` open one artist or one favorites folder. */
    val artistId: Int = 0,
    val folderId: Int = 0,
    /** `offset` is the first row, and `limit` how many; zero means PageSize. */
    val offset: Int = 0,
    val limit: Int = 0,
) {
    internal constructor(json: JSONObject) : this(
        mode = Mode.of(json.getString("mode")),
        text = json.getString("text"),
        languageId = json.getInt("language_id"),
        letter = json.getString("letter"),
        artistId = json.getInt("artist_id"),
        folderId = json.getInt("folder_id"),
        offset = json.getInt("offset"),
        limit = json.getInt("limit"),
    )

    internal fun toJson(): JSONObject = JSONObject()
        .put("mode", mode.raw)
        .put("text", text)
        .put("language_id", languageId)
        .put("letter", letter)
        .put("artist_id", artistId)
        .put("folder_id", folderId)
        .put("offset", offset)
        .put("limit", limit)
}

/** Capabilities says what a backend can do. The zero value is the unit's. */
@Immutable
data class Capabilities(
    /**
     * `requests`: a song is requested for this phone's singer rather than put on the queue directly, and
     * the My songs screen is offered. The backend implements Singer.
     */
    val requests: Boolean = false,
    /** `entryIds`: queue entries carry an id and are moved and removed by it. */
    val entryIds: Boolean = false,
    /** `noMixer`: no key, tempo, volume, echo or melody controls, and no Next button beside Skip. */
    val noMixer: Boolean = false,
    /** `noCutAhead`: no "play next" or "play now". */
    val noCutAhead: Boolean = false,
    /**
     * `demo`: the machine is simulated and its songs are invented. The screens say so, and leave out what
     * makes sense only for real songs.
     */
    val demo: Boolean = false,
) {
    internal constructor(json: JSONObject) : this(
        requests = json.getBoolean("requests"),
        entryIds = json.getBoolean("entry_ids"),
        noMixer = json.getBoolean("no_mixer"),
        noCutAhead = json.getBoolean("no_cut_ahead"),
        demo = json.getBoolean("demo"),
    )
}

/**
 * Artist is a performer in the catalogue.
 *
 * Names are stored truncated to 24 characters, so long ones arrive clipped ("Zezé Di Camargo e Lucian").
 * That is the device's data, not a bug here.
 */
@Immutable
data class CatalogArtist(
    val id: Int = 0,
    val name: String = "",
    val songs: Int = 0,
) {
    internal constructor(json: JSONObject) : this(
        id = json.getInt("id"),
        name = json.getString("name"),
        songs = json.getInt("songs"),
    )
}

/** Info describes the catalogue. */
@Immutable
data class CatalogInfo(
    val project: String = "",
    val productId: Int = 0,
    val version: Int = 0,
    val songs: Int = 0,
    val artists: Int = 0,
) {
    internal constructor(json: JSONObject) : this(
        project = json.getString("project"),
        productId = json.getInt("product_id"),
        version = json.getInt("version"),
        songs = json.getInt("songs"),
        artists = json.getInt("artists"),
    )
}

/** Language is a catalogue language and how many songs it holds. */
@Immutable
data class CatalogLanguage(
    val id: Int = 0,
    val name: String = "",
    val songs: Int = 0,
) {
    internal constructor(json: JSONObject) : this(
        id = json.getInt("id"),
        name = json.getString("name"),
        songs = json.getInt("songs"),
    )
}

/** Code names a kind of failure, for an app that reacts to it. */
enum class Code(val raw: String) {
    /** `Code.FAILED` is a failure with no code of its own. Its sentence is the error itself. */
    FAILED("failed"),
    OFFLINE("offline"),
    NO_DEVICE("no-device"),
    NO_QUEUE_MANAGER("no-queue-manager"),
    BUSY("busy"),
    NOT_PLAYING("not-playing"),
    QUEUE_MANAGER("queue-manager"),
    AWAY("away"),
    NEEDS_CODE("needs-code"),
    NAME_REQUIRED("name-required"),
    REQUESTS_CLOSED("requests-closed"),
    WRONG_CODE("wrong-code"),
    UNSUPPORTED("unsupported"),
    FOLDER_NO_NAME("folder-no-name"),
    FOLDER_DUPLICATE("folder-duplicate"),
    LAST_FOLDER("last-folder"),
    NO_FOLDER("no-folder"),
    BAD_SHARE_CODE("bad-share-code"),
    DAMAGED_SHARE_CODE("damaged-share-code"),
    NOTHING_TO_SHARE("nothing-to-share"),
    FOLDER_TOO_LARGE("folder-too-large"),
    BAD_BACKUP("bad-backup"),
    NEWER_BACKUP("newer-backup"),
    EMPTY_BACKUP("empty-backup"),
    BACKUP_TOO_LARGE("backup-too-large"),
    NOTHING_INCOMING("nothing-incoming"),
    NO_SONG_LIST("no-song-list"),
    SONG_LIST_DOWNLOAD("song-list-download"),
    SONG_LIST_TOO_LARGE("song-list-too-large"),
    NOT_A_SONG_LIST("not-a-song-list"),
    NO_FILE("no-file"),
    NAME_EMPTY("name-empty"),
    CODE_EMPTY("code-empty"),
    BAD_ADDRESS("bad-address"),
    CLOSED("closed"),
    /**
     * These come from package ports/native, which Swift and Kotlin call. `Code.BAD_INPUT` and
     * `Code.UNKNOWN_STEP` are faults of the app, and `Code.INTERNAL` is one inside a step. `Code.CANCELED`
     * ends a wait that the app gave up.
     */
    BAD_INPUT("bad-input"),
    UNKNOWN_STEP("unknown-step"),
    INTERNAL("internal"),
    CANCELED("canceled"),

    /** Nothing was said: an empty text in Go. */
    UNSET(""),

    /** A value that this app does not know. */
    UNKNOWN("unknown");

    internal companion object {
        fun of(raw: String): Code = entries.firstOrNull { it.raw == raw } ?: UNKNOWN
    }
}

/** Connection is whether the karaoke machine is there. */
@Immutable
data class Connection(
    val online: Boolean = false,
    /** `address` is where the machine is, or was last. Empty while none is known. */
    val address: String = "",
    val reason: Reason = Reason.UNSET,
    /** `said` tells what is wrong, and is empty while online. */
    val said: String = "",
    /** `title` names the state for a screen reader, and `hint` says it in a few words more. */
    val title: String = "",
    val hint: String = "",
) {
    internal constructor(json: JSONObject) : this(
        online = json.getBoolean("online"),
        address = json.getString("address"),
        reason = Reason.of(json.getString("reason")),
        said = json.getString("said"),
        title = json.getString("title"),
        hint = json.getString("hint"),
    )
}

/** Control is a transport or mixer action. */
enum class Control(val raw: String) {
    PAUSE("pause"),
    STOP("stop"),
    NEXT("next"),
    SKIP("skip"),
    REPEAT("repeat"),
    MELODY("melody"),
    /** The key and the tempo move by the amount. */
    KEY("key"),
    TEMPO("tempo"),
    RESET_KEY("reset-key"),
    RESET_TEMPO("reset-tempo"),
    /** The volumes are set to the amount. `Control.REVERB` is the echo. */
    VOLUME("volume"),
    MIC("mic"),
    REVERB("reverb"),

    /** Nothing was said: an empty text in Go. */
    UNSET(""),

    /** A value that this app does not know. */
    UNKNOWN("unknown");

    internal companion object {
        fun of(raw: String): Control = entries.firstOrNull { it.raw == raw } ?: UNKNOWN
    }
}

/** EntryAction is one of a queue entry's buttons. */
enum class EntryAction(val raw: String) {
    UP("up"),
    DOWN("down"),
    REMOVE("remove"),

    /** Nothing was said: an empty text in Go. */
    UNSET(""),

    /** A value that this app does not know. */
    UNKNOWN("unknown");

    internal companion object {
        fun of(raw: String): EntryAction = entries.firstOrNull { it.raw == raw } ?: UNKNOWN
    }
}

/** Evening is what the host runs the evening with. */
@Immutable
data class Evening(
    /** `accepting` reports whether phones may request songs. */
    val accepting: Boolean = false,
    val waiting: List<WaitingSong> = emptyList(),
    val singers: List<EveningGuest> = emptyList(),
    /** `problem` is why the rest could not be read, or nil. */
    val problem: SessionError? = null,
) {
    internal constructor(json: JSONObject) : this(
        accepting = json.getBoolean("accepting"),
        waiting = json.list("waiting") { WaitingSong(getJSONObject(it)) },
        singers = json.list("singers") { EveningGuest(getJSONObject(it)) },
        problem = if (json.isNull("problem")) null else SessionError(json.getJSONObject("problem")),
    )
}

/** EveningGuest is one of the evening's singers. */
@Immutable
data class EveningGuest(
    val id: String = "",
    val name: String = "",
    /** `phone` is false for a singer the host added. */
    val phone: Boolean = false,
    /** `shown` is the name, or what to show in its place. */
    val shown: String = "",
) {
    internal constructor(json: JSONObject) : this(
        id = json.getString("id"),
        name = json.getString("name"),
        phone = json.getBoolean("phone"),
        shown = json.getString("shown"),
    )
}

/** Folder is a named collection of songs. */
@Immutable
data class FavoritesFolder(
    val id: Int = 0,
    val name: String = "",
    val songs: Int = 0,
) {
    internal constructor(json: JSONObject) : this(
        id = json.getInt("id"),
        name = json.getString("name"),
        songs = json.getInt("songs"),
    )
}

/** Filed is the answer to a change of the favorites. */
@Immutable
data class Filed(
    val said: Said = Said(),
    /** `folder` is the one that was made or renamed, and zero otherwise. */
    val folder: FavoritesFolder = FavoritesFolder(),
    /** `picker` is the folder picker as it is now, for a change that named a song. */
    val picker: FolderChoices? = null,
) {
    internal constructor(json: JSONObject) : this(
        said = Said(json.getJSONObject("said")),
        folder = FavoritesFolder(json.getJSONObject("folder")),
        picker = if (json.isNull("picker")) null else FolderChoices(json.getJSONObject("picker")),
    )
}

/** Folder is one favorites folder in a list. */
@Immutable
data class Folder(
    val id: Int = 0,
    val name: String = "",
    val songs: Int = 0,
    val countText: String = "",
) {
    internal constructor(json: JSONObject) : this(
        id = json.getInt("id"),
        name = json.getString("name"),
        songs = json.getInt("songs"),
        countText = json.getString("count_text"),
    )
}

/** `FolderChoices` is what the folder picker of one song shows. */
@Immutable
data class FolderChoices(
    val songId: Int = 0,
    val title: String = "",
    val artist: String = "",
    val folders: List<PickerFolder> = emptyList(),
    /** `favorite` reports whether the song is in any of them. */
    val favorite: Boolean = false,
    /** `allowDelete` offers to delete folders. */
    val allowDelete: Boolean = false,
) {
    internal constructor(json: JSONObject) : this(
        songId = json.getInt("song_id"),
        title = json.getString("title"),
        artist = json.getString("artist"),
        folders = json.list("folders") { PickerFolder(getJSONObject(it)) },
        favorite = json.getBoolean("favorite"),
        allowDelete = json.getBoolean("allow_delete"),
    )
}

/** FolderCode is one favorites folder as a code another device can read. */
@Immutable
data class FolderCode(
    val folder: FavoritesFolder = FavoritesFolder(),
    /** `code` is the digits. Typing them in works where a camera does not. */
    val code: String = "",
    /**
     * `tooDense` marks a folder whose code is valid but larger than a QR code can hold, at somewhere over
     * a thousand songs.
     */
    val tooDense: Boolean = false,
    /**
     * `qr` is the code as a picture, one string of 0 and 1 for each row, 1 being dark. Leave four light
     * modules around it: a reader needs them. It is empty when the code is too dense.
     */
    val qr: List<String> = emptyList(),
    /** `problem` is why there is no code, such as an empty folder, or nil. */
    val problem: SessionError? = null,
) {
    internal constructor(json: JSONObject) : this(
        folder = FavoritesFolder(json.getJSONObject("folder")),
        code = json.getString("code"),
        tooDense = json.getBoolean("too_dense"),
        qr = json.list("qr") { getString(it) },
        problem = if (json.isNull("problem")) null else SessionError(json.getJSONObject("problem")),
    )
}

/** HostAction is one of the host's actions. */
enum class HostAction(val raw: String) {
    /** These answer a waiting request, by its id. */
    ACCEPT("accept"),
    ACCEPT_NEXT("accept-next"),
    DECLINE("decline"),
    /** `HostAction.OPEN` and `HostAction.CLOSE` are for requests from phones. */
    OPEN("open"),
    CLOSE("close"),
    /**
     * `HostAction.ADD_SINGER` adds a singer without a phone, whose name is the value.
     * `HostAction.REMOVE_SINGER` takes one out, by the id.
     */
    ADD_SINGER("add-singer"),
    REMOVE_SINGER("remove-singer"),
    /** `HostAction.RESET` starts a new evening. */
    RESET("reset"),

    /** Nothing was said: an empty text in Go. */
    UNSET(""),

    /** A value that this app does not know. */
    UNKNOWN("unknown");

    internal companion object {
        fun of(raw: String): HostAction = entries.firstOrNull { it.raw == raw } ?: UNKNOWN
    }
}

/** Language is a language of the app. */
@Immutable
data class Language(
    /** `tag` is for `setLanguage`, such as "pt-BR". `name` is the language's name in itself. */
    val tag: String = "",
    val name: String = "",
) {
    internal constructor(json: JSONObject) : this(
        tag = json.getString("tag"),
        name = json.getString("name"),
    )
}

/**
 * Merged is what adding a code to a folder did: what arrived, what was already here, and what this device
 * cannot show.
 */
@Immutable
data class Merged(
    val folder: String = "",
    val folderId: Int = 0,
    val scanned: Int = 0,
    val added: Int = 0,
    val already: Int = 0,
    /**
     * `unknown` counts ids this song list does not carry. They are deliberately not stored: folder counts
     * come from the favorites database while the listing is filtered through the song list, so keeping an
     * id nothing can display would make a folder claim more songs than it shows.
     */
    val unknown: Int = 0,
    /** `text` says what was added, and `unknownText` what was left out, if anything. */
    val text: String = "",
    val unknownText: String = "",
) {
    internal constructor(json: JSONObject) : this(
        folder = json.getString("folder"),
        folderId = json.getInt("folder_id"),
        scanned = json.getInt("scanned"),
        added = json.getInt("added"),
        already = json.getInt("already"),
        unknown = json.getInt("unknown"),
        text = json.getString("text"),
        unknownText = json.getString("unknown_text"),
    )
}

/** Mixer is a mixer control with steps. */
enum class Mixer(val raw: String) {
    KEY("key"),
    TEMPO("tempo"),
    VOLUME("volume"),
    MIC("mic"),
    /** `Mixer.REVERB` is the echo. */
    REVERB("reverb"),

    /** Nothing was said: an empty text in Go. */
    UNSET(""),

    /** A value that this app does not know. */
    UNKNOWN("unknown");

    internal companion object {
        fun of(raw: String): Mixer = entries.firstOrNull { it.raw == raw } ?: UNKNOWN
    }
}

/** Mode is what the Songs screen lists. */
enum class Mode(val raw: String) {
    SONGS("songs"),
    ARTISTS("artists"),
    /** `Mode.FAVORITES` lists folders, and opening one lists its songs, as opening an artist does. */
    FAVORITES("favorites"),

    /** Nothing was said: an empty text in Go. */
    UNSET(""),

    /** A value that this app does not know. */
    UNKNOWN("unknown");

    internal companion object {
        fun of(raw: String): Mode = entries.firstOrNull { it.raw == raw } ?: UNKNOWN
    }
}

/** MySongRequest is one of this phone's requests, with what the song list knows of the song. */
@Immutable
data class MySongRequest(
    val id: String = "",
    val songId: String = "",
    /** `state` is "waiting", "queued", "played", "declined" or "withdrawn". */
    val state: String = "",
    /** `position` is the place in the queue, from 1, or 0 when not queued. */
    val position: Int = 0,
    /**
     * `title` is empty for a song the song list does not know. `name` is the title, or the number in its
     * place.
     */
    val title: String = "",
    val name: String = "",
    val artist: String = "",
    /** `stateText` is `state` in words. */
    val stateText: String = "",
    /** `canWithdraw` reports whether the song can still be taken back. */
    val canWithdraw: Boolean = false,
    /**
     * `favoriteId` is `songId` as a number, for the favorites star; zero when the id is not a number, and
     * then the star is left out.
     */
    val favoriteId: Int = 0,
    /** `favorite` reports whether the song is filed in any favorites folder. */
    val favorite: Boolean = false,
) {
    internal constructor(json: JSONObject) : this(
        id = json.getString("id"),
        songId = json.getString("song_id"),
        state = json.getString("state"),
        position = json.getInt("position"),
        title = json.getString("title"),
        name = json.getString("name"),
        artist = json.getString("artist"),
        stateText = json.getString("state_text"),
        canWithdraw = json.getBoolean("can_withdraw"),
        favoriteId = json.getInt("favorite_id"),
        favorite = json.getBoolean("favorite"),
    )
}

/** MySongs is this phone's singer at a queue manager, and their requests. */
@Immutable
data class MySongs(
    /** `name` is empty until the singer is named. */
    val name: String = "",
    /** `accepting` is false while the host has closed requests. */
    val accepting: Boolean = false,
    val requests: List<MySongRequest> = emptyList(),
    /** `problem` is why the rest could not be read, or nil. */
    val problem: SessionError? = null,
) {
    internal constructor(json: JSONObject) : this(
        name = json.getString("name"),
        accepting = json.getBoolean("accepting"),
        requests = json.list("requests") { MySongRequest(getJSONObject(it)) },
        problem = if (json.isNull("problem")) null else SessionError(json.getJSONObject("problem")),
    )
}

/** Now is what the Now screen shows. */
@Immutable
data class Now(
    val online: Boolean = false,
    /** `hasSong` is false while nothing plays; `next` may still name a song. */
    val hasSong: Boolean = false,
    val title: String = "",
    val artist: String = "",
    val songId: String = "",
    /** `position` is how far into the song it is, as "1:05", and `seconds` the same as a number. */
    val position: String = "",
    val seconds: Int = 0,
    val next: String = "",
    val key: Int = 0,
    val tempo: Int = 0,
    /** The volumes are below zero while the machine has not told them. */
    val volume: Int = 0,
    val mic: Int = 0,
    val echo: Int = 0,
    val lyrics: List<String> = emptyList(),
    val caps: Capabilities = Capabilities(),
    /**
     * `favoriteId` is `songId` as a number, for the favorites star; zero when the song has no usable id,
     * and then the star is left out.
     */
    val favoriteId: Int = 0,
    /** `favorite` reports whether the song is filed in any favorites folder. */
    val favorite: Boolean = false,
) {
    internal constructor(json: JSONObject) : this(
        online = json.getBoolean("online"),
        hasSong = json.getBoolean("has_song"),
        title = json.getString("title"),
        artist = json.getString("artist"),
        songId = json.getString("song_id"),
        position = json.getString("position"),
        seconds = json.getInt("seconds"),
        next = json.getString("next"),
        key = json.getInt("key"),
        tempo = json.getInt("tempo"),
        volume = json.getInt("volume"),
        mic = json.getInt("mic"),
        echo = json.getInt("echo"),
        lyrics = json.list("lyrics") { getString(it) },
        caps = Capabilities(json.getJSONObject("caps")),
        favoriteId = json.getInt("favorite_id"),
        favorite = json.getBoolean("favorite"),
    )
}

/** PickerFolder is one folder of the picker. */
@Immutable
data class PickerFolder(
    val id: Int = 0,
    val name: String = "",
    val songs: Int = 0,
    /** `in` reports whether the song is filed in it, so a tap files it or takes it out. */
    val `in`: Boolean = false,
) {
    internal constructor(json: JSONObject) : this(
        id = json.getInt("id"),
        name = json.getString("name"),
        songs = json.getInt("songs"),
        `in` = json.getBoolean("in"),
    )
}

/** Place is where somebody left the song list. */
@Immutable
data class Place(
    /** `request` reads the list again, from its first row. */
    val request: BrowseRequest = BrowseRequest(),
    /** `row` is the first row that was on the screen. Zero after two hours. */
    val row: Int = 0,
    /**
     * `songText` is the search among songs and artists, and `favoritesText` the one among the favorites.
     * The one that is not in `request` waits for its list.
     */
    val songText: String = "",
    val favoritesText: String = "",
) {
    internal constructor(json: JSONObject) : this(
        request = BrowseRequest(json.getJSONObject("request")),
        row = json.getInt("row"),
        songText = json.getString("song_text"),
        favoritesText = json.getString("favorites_text"),
    )
}

/** Preferences is what the person chose in the app. */
@Immutable
data class Preferences(
    /**
     * `language` is the chosen language's tag, or empty while the app follows the device. `speaks` is the
     * one in use.
     */
    val language: String = "",
    val speaks: String = "",
    /** `languages` are the ones to choose from. */
    val languages: List<Language> = emptyList(),
    /** `address` is the machine's address typed in the app, or empty while the app searches for it. */
    val address: String = "",
    /** `showActions` shows the buttons that play a song next or at once. It is off at each start. */
    val showActions: Boolean = false,
) {
    internal constructor(json: JSONObject) : this(
        language = json.getString("language"),
        speaks = json.getString("speaks"),
        languages = json.list("languages") { Language(getJSONObject(it)) },
        address = json.getString("address"),
        showActions = json.getBoolean("show_actions"),
    )
}

/** QueueList is the queue as a screen shows it. */
@Immutable
data class QueueList(
    /** `entries` may be only the first of them; `total` counts them all. */
    val entries: List<QueuedSong> = emptyList(),
    val total: Int = 0,
    /** `countText` is `total` in words. */
    val countText: String = "",
    /** `offline` is true when there is no machine to ask for the list. */
    val offline: Boolean = false,
    /**
     * `pending` is true while no list has arrived yet, so a screen can say it is loading rather than claim
     * the queue is empty.
     */
    val pending: Boolean = false,
    val caps: Capabilities = Capabilities(),
) {
    internal constructor(json: JSONObject) : this(
        entries = json.list("entries") { QueuedSong(getJSONObject(it)) },
        total = json.getInt("total"),
        countText = json.getString("count_text"),
        offline = json.getBoolean("offline"),
        pending = json.getBoolean("pending"),
        caps = Capabilities(json.getJSONObject("caps")),
    )
}

/** QueuedSong is one entry of the queue. */
@Immutable
data class QueuedSong(
    /** `position` counts from 1. */
    val position: Int = 0,
    /** `entryId` is what EntryAction takes. */
    val entryId: String = "",
    val songId: String = "",
    /**
     * `title` is empty for a song the song list does not know. `name` is the title, or the number in its
     * place.
     */
    val title: String = "",
    val name: String = "",
    val artist: String = "",
    /** `by` names who reserved it. */
    val by: String = "",
    /**
     * `favoriteId` is `songId` as a number, for the favorites star; zero when the id is not a number, and
     * then the star is left out.
     */
    val favoriteId: Int = 0,
    /** `favorite` reports whether the song is filed in any favorites folder. */
    val favorite: Boolean = false,
) {
    internal constructor(json: JSONObject) : this(
        position = json.getInt("position"),
        entryId = json.getString("entry_id"),
        songId = json.getString("song_id"),
        title = json.getString("title"),
        name = json.getString("name"),
        artist = json.getString("artist"),
        by = json.getString("by"),
        favoriteId = json.getInt("favorite_id"),
        favorite = json.getBoolean("favorite"),
    )
}

/** ReadCode is what a folder code from another device holds. Nothing is written until `mergeCode`. */
@Immutable
data class ReadCode(
    /** `code` is the code that was read, to hand to `mergeCode`. */
    val code: String = "",
    /**
     * `name` is the folder it came from. Showing it is how somebody notices that they have read the wrong
     * one.
     */
    val name: String = "",
    val songs: Int = 0,
    val countText: String = "",
    /**
     * `folders` are this device's folders, to choose where the songs go. `folderId` is the one with the
     * same name, or zero; `newName` is then a new folder to offer.
     */
    val folders: List<Folder> = emptyList(),
    val folderId: Int = 0,
    val newName: String = "",
) {
    internal constructor(json: JSONObject) : this(
        code = json.getString("code"),
        name = json.getString("name"),
        songs = json.getInt("songs"),
        countText = json.getString("count_text"),
        folders = json.list("folders") { Folder(getJSONObject(it)) },
        folderId = json.getInt("folder_id"),
        newName = json.getString("new_name"),
    )
}

/** Reason is why the karaoke machine is not available. */
enum class Reason(val raw: String) {
    BUSY("busy"),
    UNREACHABLE("unreachable"),
    /** `Reason.AWAY`: the queue manager answers, but the unit is not connected to it. */
    AWAY("away"),
    QUEUE_MANAGER("queue-manager"),
    /**
     * `Reason.SEARCHING` and `Reason.SEARCHING_QUEUE`: nothing has been found yet, a unit or a queue
     * manager.
     */
    SEARCHING("searching"),
    SEARCHING_QUEUE("searching-queue"),

    /** Nothing was said: an empty text in Go. */
    UNSET(""),

    /** A value that this app does not know. */
    UNKNOWN("unknown");

    internal companion object {
        fun of(raw: String): Reason = entries.firstOrNull { it.raw == raw } ?: UNKNOWN
    }
}

/** Received is what the other app sent, to ask before adding it. One field is set. */
@Immutable
data class Received(
    /** `folder` is for `mergeCode`, with its Code. */
    val folder: ReadCode? = null,
    /** `backup` is for `restoreBackup`, with the Data of the transfer. */
    val backup: BackupRead? = null,
) {
    internal constructor(json: JSONObject) : this(
        folder = if (json.isNull("folder")) null else ReadCode(json.getJSONObject("folder")),
        backup = if (json.isNull("backup")) null else BackupRead(json.getJSONObject("backup")),
    )
}

/** Restored is what restoring a backup did. */
@Immutable
data class Restored(
    /** `folders` is how many the file held, `created` how many of those were not here. */
    val folders: Int = 0,
    val created: Int = 0,
    /**
     * `read` is the songs in the file; `added`, `already` and `unknown` split what became of them, as in
     * Merged.
     */
    val read: Int = 0,
    val added: Int = 0,
    val already: Int = 0,
    val unknown: Int = 0,
    /**
     * `text` says what was added, `detail` what was read, and `unknownText` what was left out, if
     * anything.
     */
    val text: String = "",
    val detail: String = "",
    val unknownText: String = "",
) {
    internal constructor(json: JSONObject) : this(
        folders = json.getInt("folders"),
        created = json.getInt("created"),
        read = json.getInt("read"),
        added = json.getInt("added"),
        already = json.getInt("already"),
        unknown = json.getInt("unknown"),
        text = json.getString("text"),
        detail = json.getString("detail"),
        unknownText = json.getString("unknown_text"),
    )
}

/** Said is a sentence to show for a moment, such as a toast. */
@Immutable
data class Said(
    val tone: Tone = Tone.UNSET,
    val text: String = "",
) {
    internal constructor(json: JSONObject) : this(
        tone = Tone.of(json.getString("tone")),
        text = json.getString("text"),
    )
}

/** `SessionError` is a failure as an app gets it: a code to act on and the sentence to show. */
@Immutable
data class SessionError(
    val code: Code = Code.UNSET,
    val said: String = "",
) {
    internal constructor(json: JSONObject) : this(
        code = Code.of(json.getString("code")),
        said = json.getString("said"),
    )
}

/** `SessionOptions` says which app to open, and what only the platform knows. */
@Immutable
data class SessionOptions(
    /**
     * `backend` is BackendUnit, the default, or BackendQueue. It is fixed when an app is built, and never
     * the person's choice.
     */
    val backend: String = "",
    /** `dir` is the app's data folder. It is made when it is not there. Two sessions never share one. */
    val dir: String = "",
    /** `languages` are the device's, best first, such as "pt-BR". */
    val languages: List<String> = emptyList(),
    /**
     * `name` is what the unit shows beside songs queued here, such as the phone's model. Empty means the
     * host name.
     */
    val name: String = "",
    /**
     * `address` is where the machine is, for a developer. The app searches when it is empty, and an
     * address typed in the app wins.
     */
    val address: String = "",
    /**
     * `sweep` searches by trying every address of the local networks. iOS needs it, and so does the queue
     * app on Android. `networks` are the ones to try, each this device's address and prefix, where Go
     * cannot list them.
     */
    val sweep: Boolean = false,
    val networks: List<String> = emptyList(),
    /**
     * `updateCheck` looks for a newer version once a day. It does nothing in a build for an app store, nor
     * on iOS. `dns` lists the DNS servers for it, as IP addresses, where Go cannot find the system's.
     */
    val updateCheck: Boolean = false,
    val dns: List<String> = emptyList(),
    /** `allowFolderDelete` lets the app delete a folder with its songs. */
    val allowFolderDelete: Boolean = false,
    /**
     * `verbose` logs more, and with addresses in it. It is for a developer. Package ports/native makes the
     * Logger by it.
     */
    val verbose: Boolean = false,
    /**
     * `timeZone` is the name of the device's time zone, and `timeZoneOffset` its seconds east of UTC, for
     * a phone, where Go finds neither. They are set for the whole program. An empty name changes nothing;
     * see LocalZone.
     */
    val timeZone: String = "",
    val timeZoneOffset: Int = 0,
) {
    internal constructor(json: JSONObject) : this(
        backend = json.getString("backend"),
        dir = json.getString("dir"),
        languages = json.list("languages") { getString(it) },
        name = json.getString("name"),
        address = json.getString("address"),
        sweep = json.getBoolean("sweep"),
        networks = json.list("networks") { getString(it) },
        updateCheck = json.getBoolean("update_check"),
        dns = json.list("dns") { getString(it) },
        allowFolderDelete = json.getBoolean("allow_folder_delete"),
        verbose = json.getBoolean("verbose"),
        timeZone = json.getString("time_zone"),
        timeZoneOffset = json.getInt("time_zone_offset"),
    )

    internal fun toJson(): JSONObject = JSONObject()
        .put("backend", backend)
        .put("dir", dir)
        .put("languages", JSONArray(languages))
        .put("name", name)
        .put("address", address)
        .put("sweep", sweep)
        .put("networks", JSONArray(networks))
        .put("update_check", updateCheck)
        .put("dns", JSONArray(dns))
        .put("allow_folder_delete", allowFolderDelete)
        .put("verbose", verbose)
        .put("time_zone", timeZone)
        .put("time_zone_offset", timeZoneOffset)
}

/** `SettingsState` is what the Settings screen shows, apart from the queue manager's part, which is Access. */
@Immutable
data class SettingsState(
    /** `hasName` offers the name the unit shows beside songs queued from here. Only the unit has one. */
    val hasName: Boolean = false,
    val name: String = "",
    /**
     * `hasMachine` shows `machine`, which says where the karaoke machine is and whether the session is up.
     * Only the unit has one; Access shows the queue manager's.
     */
    val hasMachine: Boolean = false,
    val machine: String = "",
    /** `songs` describes the song list, and `hasSongs` says whether there is one. */
    val hasSongs: Boolean = false,
    val songs: CatalogInfo = CatalogInfo(),
    val songsText: String = "",
    /** `savesSongs` offers to save a copy of the song list. */
    val savesSongs: Boolean = false,
    /** `hasAccess` offers Access. */
    val hasAccess: Boolean = false,
    /** `updates` is the check for newer versions, or nil in a copy without one. */
    val updates: UpdateSettings? = null,
    /** `privacy` is the address of the privacy policy. */
    val privacy: String = "",
) {
    internal constructor(json: JSONObject) : this(
        hasName = json.getBoolean("has_name"),
        name = json.getString("name"),
        hasMachine = json.getBoolean("has_machine"),
        machine = json.getString("machine"),
        hasSongs = json.getBoolean("has_songs"),
        songs = CatalogInfo(json.getJSONObject("songs")),
        songsText = json.getString("songs_text"),
        savesSongs = json.getBoolean("saves_songs"),
        hasAccess = json.getBoolean("has_access"),
        updates = if (json.isNull("updates")) null else UpdateSettings(json.getJSONObject("updates")),
        privacy = json.getString("privacy"),
    )
}

/** Song is one row of a song list. */
@Immutable
data class Song(
    val id: Int = 0,
    val title: String = "",
    val artist: String = "",
    val language: String = "",
    val languageId: Int = 0,
    /** `favorite` reports whether the song is in any favorites folder. */
    val favorite: Boolean = false,
) {
    internal constructor(json: JSONObject) : this(
        id = json.getInt("id"),
        title = json.getString("title"),
        artist = json.getString("artist"),
        language = json.getString("language"),
        languageId = json.getInt("language_id"),
        favorite = json.getBoolean("favorite"),
    )
}

/** SongAction is one of a song's buttons. */
enum class SongAction(val raw: String) {
    /**
     * `SongAction.RESERVE` puts the song at the end of the queue, and `SongAction.RESERVE_TOP` at its
     * start. `SongAction.PLAY` plays it at once, and `SongAction.REMOVE` takes it out of the queue.
     */
    RESERVE("reserve"),
    RESERVE_TOP("reserve-top"),
    PLAY("play"),
    REMOVE("remove"),
    /** `SongAction.REQUEST` asks the queue manager for the song, for this phone's singer. */
    REQUEST("request"),

    /** Nothing was said: an empty text in Go. */
    UNSET(""),

    /** A value that this app does not know. */
    UNKNOWN("unknown");

    internal companion object {
        fun of(raw: String): SongAction = entries.firstOrNull { it.raw == raw } ?: UNKNOWN
    }
}

/** SongDone is what queueing, playing or removing a song came to. */
@Immutable
data class SongDone(
    val action: String = "",
    val songId: String = "",
    /** `acknowledged` is false when the machine did not confirm the command. */
    val acknowledged: Boolean = false,
    /** `label` is one or two words for the song's own row, and `said` the sentence. */
    val label: String = "",
    val said: Said = Said(),
) {
    internal constructor(json: JSONObject) : this(
        action = json.getString("action"),
        songId = json.getString("song_id"),
        acknowledged = json.getBoolean("acknowledged"),
        label = json.getString("label"),
        said = Said(json.getJSONObject("said")),
    )
}

/** SongList is how far the song list is. */
@Immutable
data class SongList(
    /**
     * `ready` is set while there is one, with `songs` songs. A screen reads its rows again when it becomes
     * set.
     */
    val ready: Boolean = false,
    val songs: Int = 0,
    val songsText: String = "",
    /** `demo` is set for the demo's own song list. A screen that holds rows of the other one drops them. */
    val demo: Boolean = false,
    /** `text` says, while there is none, that it arrives or where it comes from. */
    val text: String = "",
    /**
     * `downloading` is set while it arrives. `have` and `total` are the bytes so far and in all. `total`
     * and `percent` are zero while nobody knows how many.
     */
    val downloading: Boolean = false,
    val have: Int = 0,
    val total: Int = 0,
    val percent: Int = 0,
    /** `canImport` offers to take one from a file. */
    val canImport: Boolean = false,
    /** `problem` is why the last download failed, or nil. */
    val problem: SessionError? = null,
) {
    internal constructor(json: JSONObject) : this(
        ready = json.getBoolean("ready"),
        songs = json.getInt("songs"),
        songsText = json.getString("songs_text"),
        demo = json.getBoolean("demo"),
        text = json.getString("text"),
        downloading = json.getBoolean("downloading"),
        have = json.getInt("have"),
        total = json.getInt("total"),
        percent = json.getInt("percent"),
        canImport = json.getBoolean("can_import"),
        problem = if (json.isNull("problem")) null else SessionError(json.getJSONObject("problem")),
    )
}

/** Tone is how a sentence is meant. */
enum class Tone(val raw: String) {
    INFO("info"),
    GOOD("good"),
    WARN("warn"),
    BAD("bad"),

    /** Nothing was said: an empty text in Go. */
    UNSET(""),

    /** A value that this app does not know. */
    UNKNOWN("unknown");

    internal companion object {
        fun of(raw: String): Tone = entries.firstOrNull { it.raw == raw } ?: UNKNOWN
    }
}

/**
 * Transfer is favorites on their way between CK Karaoke and CK Queue Remote on one phone. The phone app
 * carries it. Both apps keep separate favorites, and the one that receives asks before it adds anything.
 */
@Immutable
data class Transfer(
    /**
     * `kind` is TransferFolder, whose `data` is a folder code, or TransferBackup, whose `data` is a backup
     * file.
     */
    val kind: String = "",
    val data: String = "",
) {
    internal constructor(json: JSONObject) : this(
        kind = json.getString("kind"),
        data = json.getString("data"),
    )

    internal fun toJson(): JSONObject = JSONObject()
        .put("kind", kind)
        .put("data", data)
}

/**
 * Something that changed. Each holds the whole of it: a screen replaces what it had. Updates of different
 * kinds come in no fixed order.
 */
@Immutable
sealed interface Update {
    data class App(val app: com.rrgmc.ckkaraoke.core.AppState) : Update

    data class Connection(val connection: com.rrgmc.ckkaraoke.core.Connection) : Update

    data class Now(val now: com.rrgmc.ckkaraoke.core.Now) : Update

    data class Queue(val queue: com.rrgmc.ckkaraoke.core.QueueList) : Update

    data class SongList(val songList: com.rrgmc.ckkaraoke.core.SongList) : Update

    /** MySongs, Evening and Access are told only while the app has those screens; see AppState. */
    data class MySongs(val mySongs: com.rrgmc.ckkaraoke.core.MySongs) : Update

    data class Evening(val evening: com.rrgmc.ckkaraoke.core.Evening) : Update

    data class Access(val access: com.rrgmc.ckkaraoke.core.Access) : Update

    /** UpdateNotice has no Version when there is nothing to show. */
    data class UpdateNotice(val updateNotice: com.rrgmc.ckkaraoke.core.UpdateNotice) : Update

    data class Preferences(val preferences: com.rrgmc.ckkaraoke.core.Preferences) : Update

    /** Notice is a sentence to show for a moment. */
    data class Notice(val notice: com.rrgmc.ckkaraoke.core.Said) : Update

    /** A kind that this app does not know. */
    data class Unknown(val kind: String) : Update

    companion object {
        internal fun of(json: JSONObject): Update = when (val kind = json.getString("kind")) {
            "app" -> App(com.rrgmc.ckkaraoke.core.AppState(json.getJSONObject("app")))
            "connection" -> Connection(com.rrgmc.ckkaraoke.core.Connection(json.getJSONObject("connection")))
            "now" -> Now(com.rrgmc.ckkaraoke.core.Now(json.getJSONObject("now")))
            "queue" -> Queue(com.rrgmc.ckkaraoke.core.QueueList(json.getJSONObject("queue")))
            "song_list" -> SongList(com.rrgmc.ckkaraoke.core.SongList(json.getJSONObject("song_list")))
            "my_songs" -> MySongs(com.rrgmc.ckkaraoke.core.MySongs(json.getJSONObject("my_songs")))
            "evening" -> Evening(com.rrgmc.ckkaraoke.core.Evening(json.getJSONObject("evening")))
            "access" -> Access(com.rrgmc.ckkaraoke.core.Access(json.getJSONObject("access")))
            "update_notice" -> UpdateNotice(com.rrgmc.ckkaraoke.core.UpdateNotice(json.getJSONObject("update_notice")))
            "preferences" -> Preferences(com.rrgmc.ckkaraoke.core.Preferences(json.getJSONObject("preferences")))
            "notice" -> Notice(com.rrgmc.ckkaraoke.core.Said(json.getJSONObject("notice")))
            else -> Unknown(kind)
        }
    }
}

/** UpdateNotice tells about a newer version of the app. */
@Immutable
data class UpdateNotice(
    val app: String = "",
    /** `version` is the newer one, or empty when there is nothing to tell. */
    val version: String = "",
    /** `said` is the sentence. */
    val said: String = "",
    /**
     * `link` is the download for this system when `download` is true, or else the release page. `notes` is
     * the release page.
     */
    val link: String = "",
    val download: Boolean = false,
    val notes: String = "",
) {
    internal constructor(json: JSONObject) : this(
        app = json.getString("app"),
        version = json.getString("version"),
        said = json.getString("said"),
        link = json.getString("link"),
        download = json.getBoolean("download"),
        notes = json.getString("notes"),
    )
}

/** UpdateSettings is the switch of the check for newer versions. */
@Immutable
data class UpdateSettings(
    /** `version` is the running one. */
    val version: String = "",
    val enabled: Boolean = false,
    /** `newer` is the version that is out, or empty. */
    val newer: String = "",
    /** `checked` and `failed` report a check the user just asked for. */
    val checked: Boolean = false,
    val failed: Boolean = false,
    /** `said` is the outcome of that check, or that a newer version is out. */
    val said: String = "",
) {
    internal constructor(json: JSONObject) : this(
        version = json.getString("version"),
        enabled = json.getBoolean("enabled"),
        newer = json.getString("newer"),
        checked = json.getBoolean("checked"),
        failed = json.getBoolean("failed"),
        said = json.getString("said"),
    )
}

/** WaitingSong is a request waiting for the host. */
@Immutable
data class WaitingSong(
    val id: String = "",
    val songId: String = "",
    val singer: String = "",
    /**
     * `title` is empty for a song the song list does not know. `name` is the title, or the number in its
     * place.
     */
    val title: String = "",
    val name: String = "",
    val artist: String = "",
) {
    internal constructor(json: JSONObject) : this(
        id = json.getString("id"),
        songId = json.getString("song_id"),
        singer = json.getString("singer"),
        title = json.getString("title"),
        name = json.getString("name"),
        artist = json.getString("artist"),
    )
}

/**
 * `words` is every text of the app in one language, by its English text. A text with values in it is a fmt
 * format string. The steps answer with such sentences complete, so a screen needs only the plain ones from
 * here.
 */
@Immutable
data class WordTable(
    val language: String = "",
    val words: Map<String, String> = emptyMap(),
) {
    internal constructor(json: JSONObject) : this(
        language = json.getString("language"),
        words = json.texts("words"),
    )
}
