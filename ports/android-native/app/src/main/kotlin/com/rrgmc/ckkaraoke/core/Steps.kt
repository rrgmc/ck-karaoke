// Written by internal/cmd/gennative from the Go methods of session.Session. Do not edit it.

package com.rrgmc.ckkaraoke.core

import org.json.JSONArray
import org.json.JSONObject

/** The steps of an open [Session]. Each that fails throws a [SessionException]. */
abstract class SessionSteps internal constructor() {
    /** Runs a step away from the calling thread, and answers with its result. */
    internal abstract suspend fun call(step: String, values: JSONObject): Any?

    /** Runs a step that never waits. The answer is null when the session is closed. */
    internal abstract fun callNow(step: String, values: JSONObject): Any?

    /**
     * `suspend` closes the connection to the machine, for an app that leaves the screen. It returns at
     * once. `waitSuspended` says when the phone may freeze the app. `resume` undoes it, also while the
     * connection still closes.
     */
    fun suspend() {
        callNow("suspend", JSONObject())
    }

    /**
     * `waitSuspended` waits, after `suspend`, until the machine has been told. A phone may freeze the app
     * after that, and the unit keeps no place for it. It takes about a second, and three when the unit
     * does not answer.
     */
    suspend fun waitSuspended() {
        call("waitSuspended", JSONObject())
    }

    /** `resume` connects again after `suspend`. It returns at once. */
    fun resume() {
        callNow("resume", JSONObject())
    }

    /**
     * `screenOpened` asks the queue manager again what this app may do and who waits. It tells nobody when
     * its owner changes an access level, so call this when a screen that shows them opens. `updates` tells
     * what differs.
     */
    fun screenOpened() {
        callNow("screenOpened", JSONObject())
    }

    /**
     * `setLanguage` chooses a language by its tag, or follows the device for an empty one. Everything with
     * a sentence in it is told again. A list of songs is read again by its screen.
     */
    suspend fun setLanguage(tag: String) {
        call("setLanguage", JSONObject().put("tag", tag))
    }

    /** `words` are the texts of the app in the session's language. */
    fun words(): WordTable =
        (callNow("words", JSONObject()) as JSONObject?)?.let(::WordTable) ?: WordTable()

    /** `preferences` is what the person chose in the app. */
    fun preferences(): Preferences =
        (callNow("preferences", JSONObject()) as JSONObject?)?.let(::Preferences) ?: Preferences()

    /**
     * `showActions` shows or hides the buttons that play a song next or at once. They are hidden at each
     * start, so that nobody cuts ahead by a slip of a finger.
     */
    fun showActions(on: Boolean) {
        callNow("showActions", JSONObject().put("on", on))
    }

    /** `app` says which screens the app has now. */
    suspend fun app(): AppState =
        AppState(call("app", JSONObject()) as JSONObject)

    /**
     * `connection` is whether the machine is there. Wait a moment before showing a problem: an app that
     * comes back to the front is offline for about a second.
     */
    suspend fun connection(): Connection =
        Connection(call("connection", JSONObject()) as JSONObject)

    /**
     * `connect` uses the machine at an address that somebody typed, and stays with it, also while it does
     * not answer. An empty address goes back to searching. Either way it starts at once, and `updates`
     * tells how it went.
     */
    suspend fun connect(address: String) {
        call("connect", JSONObject().put("address", address))
    }

    /** `search` looks for the machine now, and not after the next wait. */
    suspend fun search() {
        call("search", JSONObject())
    }

    /**
     * `startDemo` opens the demo: a simulated machine with a song list and favorites of its own, which
     * start anew once in each run of the app. Everything is told again. The real machine is still looked
     * for.
     */
    suspend fun startDemo() {
        call("startDemo", JSONObject())
    }

    /** `stopDemo` goes back to the real machine and its data. */
    suspend fun stopDemo() {
        call("stopDemo", JSONObject())
    }

    /** `songList` says how far the song list is. */
    suspend fun songList(): SongList =
        SongList(call("songList", JSONObject()) as JSONObject)

    /**
     * `downloadSongs` downloads the song list when there is none, and returns at once. The session does
     * that by itself when the machine answers, so this is for another attempt.
     */
    suspend fun downloadSongs() {
        call("downloadSongs", JSONObject())
    }

    /** `importSongs` takes the song list from a file, when there is none. */
    suspend fun importSongs(path: String): SongList =
        SongList(call("importSongs", JSONObject().put("path", path)) as JSONObject)

    /** `songListFile` is the path of the song list, to save a copy of it under the name flows.SongListName. */
    suspend fun songListFile(): String =
        call("songListFile", JSONObject()) as String

    /** `browse` reads one part of a list. */
    suspend fun browse(request: BrowseRequest): Browse =
        Browse(call("browse", JSONObject().put("request", request.toJson())) as JSONObject)

    /** `place` is where the song list was left, or its start. */
    suspend fun place(): Place =
        Place(call("place", JSONObject()) as JSONObject)

    /**
     * `keepPlace` keeps where the song list is, for `place`. Call it when the list goes out of sight, or
     * its filters change. row is the first row on the screen. The demo's place ends with the app.
     */
    suspend fun keepPlace(request: BrowseRequest, row: Int) {
        call("keepPlace", JSONObject().put("request", request.toJson()).put("row", row))
    }

    /**
     * `youTubeLink` is the address of a YouTube search for a song, for the system to open. The machine has
     * no part in it.
     */
    fun youTubeLink(artist: String, title: String): String =
        callNow("youTubeLink", JSONObject().put("artist", artist).put("title", title)) as String? ?: ""

    /**
     * `songAction` runs one of a song's buttons. A machine that did not confirm the command is no error:
     * the answer says so.
     */
    suspend fun songAction(action: SongAction, songId: String): SongDone =
        SongDone(call("songAction", JSONObject().put("action", action.raw).put("songID", songId)) as JSONObject)

    /**
     * `queue` is the songs that wait. It asks the machine for them as well, and `updates` tells the
     * answer.
     */
    suspend fun queue(): QueueList =
        QueueList(call("queue", JSONObject()) as JSONObject)

    /**
     * `entryAction` moves a queue entry by one place, or removes it, and answers with the queue. A move on
     * a unit takes seconds, and works only while a song plays.
     */
    suspend fun entryAction(action: EntryAction, entryId: String): QueueList =
        QueueList(call("entryAction", JSONObject().put("action", action.raw).put("entryID", entryId)) as JSONObject)

    /** `now` is what plays now. */
    suspend fun now(): Now =
        Now(call("now", JSONObject()) as JSONObject)

    /**
     * `control` runs a transport or mixer action, and answers with the new state. Only the key, the tempo
     * and the volumes use amount, and only the microphone's volume uses mic, which is 1 or 2. Presses run
     * one after the other.
     */
    suspend fun control(action: Control, amount: Int = 0, mic: Int = 0): Now =
        Now(call("control", JSONObject().put("action", action.raw).put("amount", amount).put("mic", mic)) as JSONObject)

    /**
     * `nudge` moves one mixer control by one step, up for a direction above zero and down otherwise. At
     * the end of its range it stays there.
     */
    suspend fun nudge(control: Mixer, direction: Int, mic: Int = 0): Now =
        Now(call("nudge", JSONObject().put("control", control.raw).put("direction", direction).put("mic", mic)) as JSONObject)

    /** `folderPicker` reads the folders that a song can be filed in. */
    suspend fun folderPicker(songId: Int): FolderChoices =
        FolderChoices(call("folderPicker", JSONObject().put("songID", songId)) as JSONObject)

    /** `toggleFavorite` files a song into a folder, or takes it out. */
    suspend fun toggleFavorite(folderId: Int, songId: Int): Filed =
        Filed(call("toggleFavorite", JSONObject().put("folderID", folderId).put("songID", songId)) as JSONObject)

    /** `removeFavorite` takes a song out of a folder. */
    suspend fun removeFavorite(folderId: Int, songId: Int): Filed =
        Filed(call("removeFavorite", JSONObject().put("folderID", folderId).put("songID", songId)) as JSONObject)

    /**
     * `createFolder` makes a folder. A songID other than zero answers with that song's folder picker; the
     * song is not filed.
     */
    suspend fun createFolder(name: String, songId: Int): Filed =
        Filed(call("createFolder", JSONObject().put("name", name).put("songID", songId)) as JSONObject)

    /** `renameFolder` renames a folder. */
    suspend fun renameFolder(folderId: Int, name: String): Filed =
        Filed(call("renameFolder", JSONObject().put("folderID", folderId).put("name", name)) as JSONObject)

    /** `deleteFolder` deletes a folder with what is filed in it, in an app that allows it. */
    suspend fun deleteFolder(folderId: Int): Filed =
        Filed(call("deleteFolder", JSONObject().put("folderID", folderId)) as JSONObject)

    /** `folderCode` makes the code and the QR code of a folder. */
    suspend fun folderCode(folderId: Int): FolderCode =
        FolderCode(call("folderCode", JSONObject().put("folderID", folderId)) as JSONObject)

    /**
     * `readCode` says what a scanned or typed code holds, and where its songs could go. Nothing is
     * written.
     */
    suspend fun readCode(code: String): ReadCode =
        ReadCode(call("readCode", JSONObject().put("code", code)) as JSONObject)

    /**
     * `mergeCode` adds the songs of a code to a folder, or with a folderID of zero to the folder that the
     * code names, which is made when there is none.
     */
    suspend fun mergeCode(code: String, folderId: Int): Merged =
        Merged(call("mergeCode", JSONObject().put("code", code).put("folderID", folderId)) as JSONObject)

    /** `backupContents` is what a backup would hold now. */
    suspend fun backupContents(): BackupContents =
        BackupContents(call("backupContents", JSONObject()) as JSONObject)

    /** `writeBackup` makes the backup file of every folder. */
    suspend fun writeBackup(): BackupFile =
        BackupFile(call("writeBackup", JSONObject()) as JSONObject)

    /** `readBackup` says what a backup file holds. Nothing is written. */
    suspend fun readBackup(content: String): BackupRead =
        BackupRead(call("readBackup", JSONObject().put("content", content)) as JSONObject)

    /** `restoreBackup` adds what a backup file holds. Nothing is removed. */
    suspend fun restoreBackup(content: String): Restored =
        Restored(call("restoreBackup", JSONObject().put("content", content)) as JSONObject)

    /** `sendFolder` makes what the other app on this phone receives to add a folder. */
    suspend fun sendFolder(folderId: Int): Transfer =
        Transfer(call("sendFolder", JSONObject().put("folderID", folderId)) as JSONObject)

    /** `sendBackup` makes what the other app on this phone receives to add every folder. */
    suspend fun sendBackup(): Transfer =
        Transfer(call("sendBackup", JSONObject()) as JSONObject)

    /**
     * `receive` reads what the other app on this phone sent. Nothing is added yet. It leaves the demo
     * first, because the songs are for the real favorites.
     */
    suspend fun receive(transfer: Transfer): Received =
        Received(call("receive", JSONObject().put("transfer", transfer.toJson())) as JSONObject)

    /** `access` asks the queue manager what this app may do there. */
    suspend fun access(): Access =
        Access(call("access", JSONObject()) as JSONObject)

    /** `enterCode` exchanges an access code for a level. */
    suspend fun enterCode(code: String): Said =
        Said(call("enterCode", JSONObject().put("code", code)) as JSONObject)

    /** `forgetCode` goes back to the level of a phone without a code. */
    suspend fun forgetCode() {
        call("forgetCode", JSONObject())
    }

    /** `mySongs` reads this phone's singer and their requests. */
    suspend fun mySongs(): MySongs =
        MySongs(call("mySongs", JSONObject()) as JSONObject)

    /** `nameSinger` names this phone's singer. */
    suspend fun nameSinger(name: String): Said =
        Said(call("nameSinger", JSONObject().put("name", name)) as JSONObject)

    /** `withdraw` takes back one of this phone's requests. */
    suspend fun withdraw(requestId: String) {
        call("withdraw", JSONObject().put("requestID", requestId))
    }

    /** `evening` reads the requests that wait for the host, and the singers. */
    suspend fun evening(): Evening =
        Evening(call("evening", JSONObject()) as JSONObject)

    /** `hostAction` runs one of the host's actions. An action that needs no id or no value ignores it. */
    suspend fun hostAction(action: HostAction, id: String = "", value: String = "") {
        call("hostAction", JSONObject().put("action", action.raw).put("id", id).put("value", value))
    }

    /** `settings` is what the Settings screen shows, without `preferences`. */
    suspend fun settings(): SettingsState =
        SettingsState(call("settings", JSONObject()) as JSONObject)

    /**
     * `saveName` keeps the name that the unit shows beside songs queued here, and answers with it as it is
     * shown.
     */
    suspend fun saveName(name: String): Said =
        Said(call("saveName", JSONObject().put("name", name)) as JSONObject)

    /** `checkForUpdate` looks for a newer version now. */
    suspend fun checkForUpdate(): UpdateSettings =
        UpdateSettings(call("checkForUpdate", JSONObject()) as JSONObject)

    /** `enableUpdates` turns the daily check on or off. */
    suspend fun enableUpdates(on: Boolean): UpdateSettings =
        UpdateSettings(call("enableUpdates", JSONObject().put("on", on)) as JSONObject)

    /**
     * `hideUpdate` hides the notice about a newer version: until the next daily check, or with skip until
     * a later version is out.
     */
    suspend fun hideUpdate(skip: Boolean) {
        call("hideUpdate", JSONObject().put("skip", skip))
    }

    /** `tellAll` makes `updates` tell everything again, for a screen that starts anew. */
    fun tellAll() {
        callNow("tellAll", JSONObject())
    }
}

/**
 * `wordsFor` gives the words in the first of the device's languages that the app has, or in English. It is
 * for a screen that is drawn before the session opens.
 */
fun wordsFor(languages: List<String>): WordTable =
    (callFree("wordsFor", JSONObject().put("languages", JSONArray(languages))) as JSONObject?)?.let(::WordTable) ?: WordTable()
