package com.rrgmc.ckkaraoke.core

import android.os.Bundle
import android.util.Log
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.lifecycle.lifecycleScope
import com.rrgmc.ckkaraoke.R
import com.rrgmc.ckkaraoke.lists.RowList
import com.rrgmc.ckkaraoke.lists.RowListView
import com.rrgmc.ckkaraoke.lists.RowsPage
import com.rrgmc.ckkaraoke.pieces.Song as SongOfRow
import com.rrgmc.ckkaraoke.pieces.SongRow
import com.rrgmc.ckkaraoke.theme.CkTheme
import kotlin.time.Duration
import kotlin.time.Duration.Companion.minutes
import kotlin.time.Duration.Companion.seconds
import kotlin.time.TimeSource
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout

/**
 * Runs the Go core step by step on a device, with the time of each step, and then shows its songs. The steps are in
 * the system's log too, with the tag `corecheck`.
 *
 *     adb shell am start -n <app>/com.rrgmc.ckkaraoke.core.CoreCheckActivity --ez demo true
 *
 * **Without `demo`, it searches the network** for the karaoke unit.
 */
class CoreCheckActivity : ComponentActivity() {
    private val lines = mutableStateListOf<String>()
    private var songs by mutableStateOf<RowList<Unit, Song>?>(null)
    private var session: Session? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        setContent { CkTheme { Surface(Modifier.fillMaxSize()) { Check() } } }
        lifecycleScope.launch {
            try {
                check(intent.getBooleanExtra("demo", false))
            } catch (failure: Exception) {
                say("FAILED: $failure")
            }
        }
    }

    override fun onDestroy() {
        runBlocking { session?.close() }
        super.onDestroy()
    }

    @Composable
    private fun Check() {
        Column(Modifier.safeDrawingPadding()) {
            lines.forEach { Text(it, Modifier.padding(horizontal = 16.dp)) }
            songs?.let { list ->
                RowListView(list, R.drawable.ic_note) { song ->
                    SongRow(SongOfRow(song.title, song.artist, "#${song.id}", song.favorite), queue = {}, star = {})
                }
            }
        }
    }

    private suspend fun check(isDemo: Boolean) {
        val session = step("opened") { open(isDemo) }
        session.waitFor(if (isDemo) "connected" else "unit found", 2.minutes) { it.isOnline }
        session.waitFor("song list ready", 10.minutes) { it is Update.SongList && it.songList.ready }
        step("first page read") { session.browse(BrowseRequest(mode = Mode.SONGS)) }
        step("queue read") { session.queue() }
        step("suspended") {
            session.suspend()
            session.waitSuspended()
        }
        session.resume()
        session.waitFor("resumed", 1.minutes) { it.isOnline }
        step("closed") { session.close() }

        val again = step("opened for the list") { open(isDemo) }
        this.session = again
        again.waitFor("song list ready", 30.seconds) { it is Update.SongList && it.songList.ready }
        songs = RowList(Unit, lifecycleScope, { it.message ?: "" }) { _, offset, count ->
            val page = again.browse(BrowseRequest(mode = Mode.SONGS, offset = offset, limit = count))
            RowsPage(page.songs, page.hasMore, page.countText, page.emptyText)
        }
    }

    private suspend fun open(isDemo: Boolean): Session {
        if (!isDemo) return Session.open(thisDevice(this, Backend.UNIT))
        // An address of the phone itself, where nothing answers, in place of the search.
        val folder = cacheDir.resolve("core-check")
        return Session.open(thisDevice(this, Backend.UNIT, folder, "127.0.0.1:9")).also { it.startDemo() }
    }

    private val Update.isOnline get() = this is Update.Connection && connection.online

    private suspend fun Session.waitFor(name: String, limit: Duration, isWanted: (Update) -> Boolean) {
        step(name) { withTimeout(limit) { updates.first(isWanted) } }
    }

    private suspend fun <Value> step(name: String, work: suspend () -> Value): Value {
        val start = TimeSource.Monotonic.markNow()
        val value = work()
        val detail = when (value) {
            is Browse -> ", ${value.songs.size} of ${value.total} songs"
            is QueueList -> ", ${value.total} songs"
            else -> ""
        }
        say("$name: ${start.elapsedNow().inWholeMilliseconds} ms$detail")
        return value
    }

    private fun say(line: String) {
        lines += line
        Log.i("corecheck", line)
    }
}
