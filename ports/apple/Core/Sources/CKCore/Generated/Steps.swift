// Written by internal/cmd/gennative from the Go methods of session.Session. Do not edit it.

extension Session {
    /// `suspend` closes the connection to the machine, for an app that leaves the screen. It returns at once.
    /// `waitSuspended` says when the phone may freeze the app. `resume` undoes it, also while the connection
    /// still closes.
    public func suspend() {
        runNow("suspend", NoValues())
    }

    /// `waitSuspended` waits, after `suspend`, until the machine has been told. A phone may freeze the app
    /// after that, and the unit keeps no place for it. It takes about a second, and three when the unit does
    /// not answer.
    public func waitSuspended() async throws(SessionError) {
        try await run("waitSuspended", NoValues())
    }

    /// `resume` connects again after `suspend`. It returns at once.
    public func resume() {
        runNow("resume", NoValues())
    }

    /// `screenOpened` asks the queue manager again what this app may do and who waits. It tells nobody when
    /// its owner changes an access level, so call this when a screen that shows them opens. `updates` tells
    /// what differs.
    public func screenOpened() {
        runNow("screenOpened", NoValues())
    }

    /// `setLanguage` chooses a language by its tag, or follows the device for an empty one. Everything with a
    /// sentence in it is told again. A list of songs is read again by its screen.
    public func setLanguage(tag: String) async throws(SessionError) {
        struct Values: Encodable, Sendable {
            let tag: String
        }
        try await run("setLanguage", Values(tag: tag))
    }

    /// `words` are the texts of the app in the session's language.
    public func words() -> WordTable {
        return callNow("words", NoValues()) ?? WordTable()
    }

    /// `preferences` is what the person chose in the app.
    public func preferences() -> Preferences {
        return callNow("preferences", NoValues()) ?? Preferences()
    }

    /// `showActions` shows or hides the buttons that play a song next or at once. They are hidden at each
    /// start, so that nobody cuts ahead by a slip of a finger.
    public func showActions(on: Bool) {
        struct Values: Encodable, Sendable {
            let on: Bool
        }
        runNow("showActions", Values(on: on))
    }

    /// `app` says which screens the app has now.
    public func app() async throws(SessionError) -> AppState {
        return try await call("app", NoValues())
    }

    /// `connection` is whether the machine is there. Wait a moment before showing a problem: an app that
    /// comes back to the front is offline for about a second.
    public func connection() async throws(SessionError) -> Connection {
        return try await call("connection", NoValues())
    }

    /// `connect` uses the machine at an address that somebody typed, and stays with it, also while it does
    /// not answer. An empty address goes back to searching. Either way it starts at once, and `updates` tells
    /// how it went.
    public func connect(address: String) async throws(SessionError) {
        struct Values: Encodable, Sendable {
            let address: String
        }
        try await run("connect", Values(address: address))
    }

    /// `search` looks for the machine now, and not after the next wait.
    public func search() async throws(SessionError) {
        try await run("search", NoValues())
    }

    /// `startDemo` opens the demo: a simulated machine with a song list and favorites of its own, which start
    /// anew once in each run of the app. Everything is told again. The real machine is still looked for.
    public func startDemo() async throws(SessionError) {
        try await run("startDemo", NoValues())
    }

    /// `stopDemo` goes back to the real machine and its data.
    public func stopDemo() async throws(SessionError) {
        try await run("stopDemo", NoValues())
    }

    /// `songList` says how far the song list is.
    public func songList() async throws(SessionError) -> SongList {
        return try await call("songList", NoValues())
    }

    /// `downloadSongs` downloads the song list when there is none, and returns at once. The session does that
    /// by itself when the machine answers, so this is for another attempt.
    public func downloadSongs() async throws(SessionError) {
        try await run("downloadSongs", NoValues())
    }

    /// `importSongs` takes the song list from a file, when there is none.
    public func importSongs(path: String) async throws(SessionError) -> SongList {
        struct Values: Encodable, Sendable {
            let path: String
        }
        return try await call("importSongs", Values(path: path))
    }

    /// `songListFile` is the path of the song list, to save a copy of it under the name flows.SongListName.
    public func songListFile() async throws(SessionError) -> String {
        return try await call("songListFile", NoValues())
    }

    /// `browse` reads one part of a list.
    public func browse(request: BrowseRequest) async throws(SessionError) -> Browse {
        struct Values: Encodable, Sendable {
            let request: BrowseRequest
        }
        return try await call("browse", Values(request: request))
    }

    /// `place` is where the song list was left, or its start.
    public func place() async throws(SessionError) -> Place {
        return try await call("place", NoValues())
    }

    /// `keepPlace` keeps where the song list is, for `place`. Call it when the list goes out of sight, or its
    /// filters change. row is the first row on the screen. The demo's place ends with the app.
    public func keepPlace(request: BrowseRequest, row: Int) async throws(SessionError) {
        struct Values: Encodable, Sendable {
            let request: BrowseRequest
            let row: Int
        }
        try await run("keepPlace", Values(request: request, row: row))
    }

    /// `youTubeLink` is the address of a YouTube search for a song, for the system to open. The machine has
    /// no part in it.
    public func youTubeLink(artist: String, title: String) -> String {
        struct Values: Encodable, Sendable {
            let artist: String
            let title: String
        }
        return callNow("youTubeLink", Values(artist: artist, title: title)) ?? ""
    }

    /// `songAction` runs one of a song's buttons. A machine that did not confirm the command is no error: the
    /// answer says so.
    public func songAction(action: SongAction, songID: String) async throws(SessionError) -> SongDone {
        struct Values: Encodable, Sendable {
            let action: SongAction
            let songID: String
        }
        return try await call("songAction", Values(action: action, songID: songID))
    }

    /// `queue` is the songs that wait. It asks the machine for them as well, and `updates` tells the answer.
    public func queue() async throws(SessionError) -> QueueList {
        return try await call("queue", NoValues())
    }

    /// `entryAction` moves a queue entry by one place, or removes it, and answers with the queue. A move on a
    /// unit takes seconds, and works only while a song plays.
    public func entryAction(action: EntryAction, entryID: String) async throws(SessionError) -> QueueList {
        struct Values: Encodable, Sendable {
            let action: EntryAction
            let entryID: String
        }
        return try await call("entryAction", Values(action: action, entryID: entryID))
    }

    /// `now` is what plays now.
    public func now() async throws(SessionError) -> Now {
        return try await call("now", NoValues())
    }

    /// `control` runs a transport or mixer action, and answers with the new state. Only the key, the tempo
    /// and the volumes use amount, and only the microphone's volume uses mic, which is 1 or 2. Presses run
    /// one after the other.
    public func control(action: Control, amount: Int = 0, mic: Int = 0) async throws(SessionError) -> Now {
        struct Values: Encodable, Sendable {
            let action: Control
            let amount: Int
            let mic: Int
        }
        return try await call("control", Values(action: action, amount: amount, mic: mic))
    }

    /// `nudge` moves one mixer control by one step, up for a direction above zero and down otherwise. At the
    /// end of its range it stays there.
    public func nudge(control: Mixer, direction: Int, mic: Int = 0) async throws(SessionError) -> Now {
        struct Values: Encodable, Sendable {
            let control: Mixer
            let direction: Int
            let mic: Int
        }
        return try await call("nudge", Values(control: control, direction: direction, mic: mic))
    }

    /// `folderPicker` reads the folders that a song can be filed in.
    public func folderPicker(songID: Int) async throws(SessionError) -> FolderChoices {
        struct Values: Encodable, Sendable {
            let songID: Int
        }
        return try await call("folderPicker", Values(songID: songID))
    }

    /// `toggleFavorite` files a song into a folder, or takes it out.
    public func toggleFavorite(folderID: Int, songID: Int) async throws(SessionError) -> Filed {
        struct Values: Encodable, Sendable {
            let folderID: Int
            let songID: Int
        }
        return try await call("toggleFavorite", Values(folderID: folderID, songID: songID))
    }

    /// `removeFavorite` takes a song out of a folder.
    public func removeFavorite(folderID: Int, songID: Int) async throws(SessionError) -> Filed {
        struct Values: Encodable, Sendable {
            let folderID: Int
            let songID: Int
        }
        return try await call("removeFavorite", Values(folderID: folderID, songID: songID))
    }

    /// `createFolder` makes a folder. A songID other than zero answers with that song's folder picker; the
    /// song is not filed.
    public func createFolder(name: String, songID: Int) async throws(SessionError) -> Filed {
        struct Values: Encodable, Sendable {
            let name: String
            let songID: Int
        }
        return try await call("createFolder", Values(name: name, songID: songID))
    }

    /// `renameFolder` renames a folder.
    public func renameFolder(folderID: Int, name: String) async throws(SessionError) -> Filed {
        struct Values: Encodable, Sendable {
            let folderID: Int
            let name: String
        }
        return try await call("renameFolder", Values(folderID: folderID, name: name))
    }

    /// `deleteFolder` deletes a folder with what is filed in it, in an app that allows it.
    public func deleteFolder(folderID: Int) async throws(SessionError) -> Filed {
        struct Values: Encodable, Sendable {
            let folderID: Int
        }
        return try await call("deleteFolder", Values(folderID: folderID))
    }

    /// `folderCode` makes the code and the QR code of a folder.
    public func folderCode(folderID: Int) async throws(SessionError) -> FolderCode {
        struct Values: Encodable, Sendable {
            let folderID: Int
        }
        return try await call("folderCode", Values(folderID: folderID))
    }

    /// `readCode` says what a scanned or typed code holds, and where its songs could go. Nothing is written.
    public func readCode(code: String) async throws(SessionError) -> ReadCode {
        struct Values: Encodable, Sendable {
            let code: String
        }
        return try await call("readCode", Values(code: code))
    }

    /// `mergeCode` adds the songs of a code to a folder, or with a folderID of zero to the folder that the
    /// code names, which is made when there is none.
    public func mergeCode(code: String, folderID: Int) async throws(SessionError) -> Merged {
        struct Values: Encodable, Sendable {
            let code: String
            let folderID: Int
        }
        return try await call("mergeCode", Values(code: code, folderID: folderID))
    }

    /// `backupContents` is what a backup would hold now.
    public func backupContents() async throws(SessionError) -> BackupContents {
        return try await call("backupContents", NoValues())
    }

    /// `writeBackup` makes the backup file of every folder.
    public func writeBackup() async throws(SessionError) -> BackupFile {
        return try await call("writeBackup", NoValues())
    }

    /// `readBackup` says what a backup file holds. Nothing is written.
    public func readBackup(content: String) async throws(SessionError) -> BackupRead {
        struct Values: Encodable, Sendable {
            let content: String
        }
        return try await call("readBackup", Values(content: content))
    }

    /// `restoreBackup` adds what a backup file holds. Nothing is removed.
    public func restoreBackup(content: String) async throws(SessionError) -> Restored {
        struct Values: Encodable, Sendable {
            let content: String
        }
        return try await call("restoreBackup", Values(content: content))
    }

    /// `sendFolder` makes what the other app on this phone receives to add a folder.
    public func sendFolder(folderID: Int) async throws(SessionError) -> Transfer {
        struct Values: Encodable, Sendable {
            let folderID: Int
        }
        return try await call("sendFolder", Values(folderID: folderID))
    }

    /// `sendBackup` makes what the other app on this phone receives to add every folder.
    public func sendBackup() async throws(SessionError) -> Transfer {
        return try await call("sendBackup", NoValues())
    }

    /// `receive` reads what the other app on this phone sent. Nothing is added yet. It leaves the demo first,
    /// because the songs are for the real favorites.
    public func receive(transfer: Transfer) async throws(SessionError) -> Received {
        struct Values: Encodable, Sendable {
            let transfer: Transfer
        }
        return try await call("receive", Values(transfer: transfer))
    }

    /// `access` asks the queue manager what this app may do there.
    public func access() async throws(SessionError) -> Access {
        return try await call("access", NoValues())
    }

    /// `enterCode` exchanges an access code for a level.
    public func enterCode(code: String) async throws(SessionError) -> Said {
        struct Values: Encodable, Sendable {
            let code: String
        }
        return try await call("enterCode", Values(code: code))
    }

    /// `forgetCode` goes back to the level of a phone without a code.
    public func forgetCode() async throws(SessionError) {
        try await run("forgetCode", NoValues())
    }

    /// `mySongs` reads this phone's singer and their requests.
    public func mySongs() async throws(SessionError) -> MySongs {
        return try await call("mySongs", NoValues())
    }

    /// `nameSinger` names this phone's singer.
    public func nameSinger(name: String) async throws(SessionError) -> Said {
        struct Values: Encodable, Sendable {
            let name: String
        }
        return try await call("nameSinger", Values(name: name))
    }

    /// `withdraw` takes back one of this phone's requests.
    public func withdraw(requestID: String) async throws(SessionError) {
        struct Values: Encodable, Sendable {
            let requestID: String
        }
        try await run("withdraw", Values(requestID: requestID))
    }

    /// `evening` reads the requests that wait for the host, and the singers.
    public func evening() async throws(SessionError) -> Evening {
        return try await call("evening", NoValues())
    }

    /// `hostAction` runs one of the host's actions. An action that needs no id or no value ignores it.
    public func hostAction(action: HostAction, id: String = "", value: String = "") async throws(SessionError) {
        struct Values: Encodable, Sendable {
            let action: HostAction
            let id: String
            let value: String
        }
        try await run("hostAction", Values(action: action, id: id, value: value))
    }

    /// `settings` is what the Settings screen shows, without `preferences`.
    public func settings() async throws(SessionError) -> SettingsState {
        return try await call("settings", NoValues())
    }

    /// `saveName` keeps the name that the unit shows beside songs queued here, and answers with it as it is
    /// shown.
    public func saveName(name: String) async throws(SessionError) -> Said {
        struct Values: Encodable, Sendable {
            let name: String
        }
        return try await call("saveName", Values(name: name))
    }

    /// `checkForUpdate` looks for a newer version now.
    public func checkForUpdate() async throws(SessionError) -> UpdateSettings {
        return try await call("checkForUpdate", NoValues())
    }

    /// `enableUpdates` turns the daily check on or off.
    public func enableUpdates(on: Bool) async throws(SessionError) -> UpdateSettings {
        struct Values: Encodable, Sendable {
            let on: Bool
        }
        return try await call("enableUpdates", Values(on: on))
    }

    /// `hideUpdate` hides the notice about a newer version: until the next daily check, or with skip until a
    /// later version is out.
    public func hideUpdate(skip: Bool) async throws(SessionError) {
        struct Values: Encodable, Sendable {
            let skip: Bool
        }
        try await run("hideUpdate", Values(skip: skip))
    }

    /// `tellAll` makes `updates` tell everything again, for a screen that starts anew.
    public func tellAll() {
        runNow("tellAll", NoValues())
    }

    /// `wordsFor` gives the words in the first of the device's languages that the app has, or in English. It
    /// is for a screen that is drawn before the session opens.
    public static func wordsFor(languages: [String]) -> WordTable {
        struct Values: Encodable, Sendable {
            let languages: [String]
        }
        return callNow("wordsFor", Values(languages: languages)) ?? WordTable()
    }
}
