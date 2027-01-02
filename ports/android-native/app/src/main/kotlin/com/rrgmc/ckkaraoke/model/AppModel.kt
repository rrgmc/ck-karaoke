package com.rrgmc.ckkaraoke.model

import android.util.Log
import com.rrgmc.ckkaraoke.core.Access
import com.rrgmc.ckkaraoke.core.AppState
import com.rrgmc.ckkaraoke.core.Connection
import com.rrgmc.ckkaraoke.core.Evening
import com.rrgmc.ckkaraoke.core.MySongs
import com.rrgmc.ckkaraoke.core.Now
import com.rrgmc.ckkaraoke.core.Preferences
import com.rrgmc.ckkaraoke.core.QueueList
import com.rrgmc.ckkaraoke.core.Said
import com.rrgmc.ckkaraoke.core.Session
import com.rrgmc.ckkaraoke.core.SessionError
import com.rrgmc.ckkaraoke.core.SessionException
import com.rrgmc.ckkaraoke.core.SessionOptions
import com.rrgmc.ckkaraoke.core.SongList
import com.rrgmc.ckkaraoke.core.Update
import com.rrgmc.ckkaraoke.core.UpdateNotice
import com.rrgmc.ckkaraoke.words.Words
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.filterNotNull
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

/**
 * The one owner of the [Session], and its state for every screen. There is one in the process, in
 * [com.rrgmc.ckkaraoke.CkApplication].
 *
 * **No screen opens, closes or keeps a session.** A screen collects the flows, and calls a step with [run]. What
 * connects and disconnects is the flavor's [ConnectionHolder].
 *
 * A flow holds null until its first update. It keeps the last state while the connection is closed. Use this class
 * on the main thread.
 */
class AppModel internal constructor(private val scope: CoroutineScope, private val options: () -> SessionOptions) {
    private val session = MutableStateFlow<Session?>(null)
    private var openedWith: SessionOptions? = null
    private var opening: Job? = null

    private val _isConnecting = MutableStateFlow(false)
    private val _failure = MutableStateFlow<SessionError?>(null)
    private val _words = MutableStateFlow(Words())
    private val _app = MutableStateFlow<AppState?>(null)
    private val _connection = MutableStateFlow<Connection?>(null)
    private val _now = MutableStateFlow<Now?>(null)
    private val _queue = MutableStateFlow<QueueList?>(null)
    private val _songList = MutableStateFlow<SongList?>(null)
    private val _mySongs = MutableStateFlow<MySongs?>(null)
    private val _evening = MutableStateFlow<Evening?>(null)
    private val _access = MutableStateFlow<Access?>(null)
    private val _updateNotice = MutableStateFlow<UpdateNotice?>(null)
    private val _preferences = MutableStateFlow<Preferences?>(null)
    private val _notices = Channel<Said>(Channel.CONFLATED)

    /**
     * Whether the app is connected, or tries to be. It is false after *Stop* in the notification, also while the app
     * is on the screen. `CkApplication.connect` starts again.
     */
    val isConnecting: StateFlow<Boolean> = _isConnecting.asStateFlow()

    /** Why the data folder did not open, or null. Without it there is no session, and [run] waits for one. */
    val failure: StateFlow<SessionError?> = _failure.asStateFlow()

    /** The words in the language that the person chose. */
    val words: StateFlow<Words> = _words.asStateFlow()
    val app: StateFlow<AppState?> = _app.asStateFlow()

    /** Wait a moment before showing a problem: an app that comes back is offline for about a second. */
    val connection: StateFlow<Connection?> = _connection.asStateFlow()
    val now: StateFlow<Now?> = _now.asStateFlow()
    val queue: StateFlow<QueueList?> = _queue.asStateFlow()
    val songList: StateFlow<SongList?> = _songList.asStateFlow()

    /** These three are told only while the app has those screens; see [AppState]. */
    val mySongs: StateFlow<MySongs?> = _mySongs.asStateFlow()
    val evening: StateFlow<Evening?> = _evening.asStateFlow()
    val access: StateFlow<Access?> = _access.asStateFlow()
    val updateNotice: StateFlow<UpdateNotice?> = _updateNotice.asStateFlow()
    val preferences: StateFlow<Preferences?> = _preferences.asStateFlow()

    /** Sentences to show for a moment. Each goes to one collector, and a newer one replaces one that waits. */
    val notices: Flow<Said> = _notices.receiveAsFlow()

    /**
     * Runs a step: `model.run { browse(request) }`. It waits for the session to open, and throws a [SessionException]
     * when the step fails. Without a connection, every step that needs none works.
     */
    suspend fun <Result> run(step: suspend Session.() -> Result): Result = session.filterNotNull().first().step()

    /** Connects, or goes on with the connection there is. It returns at once. Only the [ConnectionHolder] calls it. */
    internal fun connect() {
        val wasConnecting = _isConnecting.value
        _isConnecting.value = true
        if (opening?.isActive == true) return
        val device = options()
        val open = session.value
        if (open != null && (wasConnecting || !hasMoved(device))) {
            open.resume()
        } else {
            opening = scope.launch { open(device) }
        }
    }

    /**
     * Whether the phone is in another network, language or time zone than the session knows. Go cannot ask Android for
     * them. A session in the demo stays, or the demo would end.
     */
    private fun hasMoved(device: SessionOptions): Boolean {
        val before = openedWith ?: return true
        if (device.dir != before.dir || device.address != before.address) return true
        // A phone that wakes up has no network for a moment.
        return device != before && device.networks.isNotEmpty() && _app.value?.demo != true
    }

    private suspend fun open(device: SessionOptions) {
        session.value?.let {
            session.value = null
            it.close()
        }
        val open = try {
            Session.open(device)
        } catch (failure: SessionException) {
            Log.w(TAG, "the session did not open", failure)
            _failure.value = failure.error
            return
        }
        _failure.value = null
        openedWith = device
        // The app may have left the screen while this waited.
        if (!_isConnecting.value) open.suspend()
        session.value = open
        scope.launch { open.updates.collect(::take) }
    }

    /**
     * Closes the connection, and returns when the machine has been told. That takes about a second, and longer when
     * it does not answer. Until then Android must not stop the process. The data stays open, so the songs and the
     * favorites still work.
     *
     * [connect] undoes it, also while this waits.
     */
    internal suspend fun disconnect() {
        _isConnecting.value = false
        opening?.join()
        if (_isConnecting.value) return
        val open = session.value ?: return
        open.suspend()
        try {
            open.waitSuspended()
        } catch (failure: SessionException) {
            Log.w(TAG, "the connection did not close", failure)
        }
    }

    private suspend fun take(update: Update) {
        when (update) {
            is Update.App -> _app.value = update.app
            is Update.Connection -> _connection.value = update.connection
            is Update.Now -> _now.value = update.now
            is Update.Queue -> _queue.value = update.queue
            is Update.SongList -> _songList.value = update.songList
            is Update.MySongs -> _mySongs.value = update.mySongs
            is Update.Evening -> _evening.value = update.evening
            is Update.Access -> _access.value = update.access
            is Update.UpdateNotice -> _updateNotice.value = update.updateNotice
            is Update.Preferences -> {
                if (update.preferences.speaks != _preferences.value?.speaks) {
                    // A table of some hundred texts, so not on the main thread.
                    withContext(Dispatchers.Default) { session.value?.words() }?.let { _words.value = Words(it.words) }
                }
                _preferences.value = update.preferences
            }
            is Update.Notice -> _notices.trySend(update.notice)
            is Update.Unknown -> {}
        }
    }

    private companion object {
        const val TAG = "ckmodel"
    }
}
