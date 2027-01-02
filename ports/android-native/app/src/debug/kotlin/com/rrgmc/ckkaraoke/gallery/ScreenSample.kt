package com.rrgmc.ckkaraoke.gallery

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.add
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.SnackbarHostState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.rrgmc.ckkaraoke.R
import com.rrgmc.ckkaraoke.lists.RowList
import com.rrgmc.ckkaraoke.lists.RowListView
import com.rrgmc.ckkaraoke.lists.RowsPage
import com.rrgmc.ckkaraoke.pieces.AppFrame
import com.rrgmc.ckkaraoke.pieces.Confirm
import com.rrgmc.ckkaraoke.pieces.EmptyState
import com.rrgmc.ckkaraoke.pieces.ExtraSwitch
import com.rrgmc.ckkaraoke.pieces.FilterMenu
import com.rrgmc.ckkaraoke.pieces.FilterOption
import com.rrgmc.ckkaraoke.pieces.FixedTop
import com.rrgmc.ckkaraoke.pieces.LetterMenu
import com.rrgmc.ckkaraoke.pieces.ListWidth
import com.rrgmc.ckkaraoke.pieces.NameKind
import com.rrgmc.ckkaraoke.pieces.NameRow
import com.rrgmc.ckkaraoke.pieces.Notice
import com.rrgmc.ckkaraoke.pieces.PickerLines
import com.rrgmc.ckkaraoke.pieces.Place
import com.rrgmc.ckkaraoke.pieces.PlayerBar
import com.rrgmc.ckkaraoke.pieces.QueueEntry
import com.rrgmc.ckkaraoke.pieces.QueueRow
import com.rrgmc.ckkaraoke.pieces.QueueStep
import com.rrgmc.ckkaraoke.pieces.RowAction
import com.rrgmc.ckkaraoke.pieces.RowLine
import com.rrgmc.ckkaraoke.pieces.SearchField
import com.rrgmc.ckkaraoke.pieces.SegmentSwitch
import com.rrgmc.ckkaraoke.pieces.Sheet
import com.rrgmc.ckkaraoke.pieces.Song
import com.rrgmc.ckkaraoke.pieces.SongRow
import com.rrgmc.ckkaraoke.pieces.TabPage
import com.rrgmc.ckkaraoke.pieces.TopTheme
import com.rrgmc.ckkaraoke.pieces.isWide
import com.rrgmc.ckkaraoke.pieces.show
import com.rrgmc.ckkaraoke.theme.palette
import com.rrgmc.ckkaraoke.words.words
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

private enum class Tab { Songs, Now, Queue, Settings }

private enum class Mode { Songs, Artists, Favorites }

private data class Narrowed(val text: String = "", val letter: String? = null)

/** An entry of the sidebar. The three lists of the Songs tab are entries of their own there. */
private data class Entry(val tab: Tab, val mode: Mode? = null)

/** The pieces in the frame of the app, on invented songs. Nothing here is how a screen has to be written. */
@Composable
internal fun ScreenSample() {
    val words = words
    val scope = rememberCoroutineScope()
    var tab by rememberSaveable { mutableStateOf(Tab.Songs) }
    var mode by rememberSaveable { mutableStateOf(Mode.Songs) }
    var showsPlayer by remember { mutableStateOf(false) }
    val notices = remember { SnackbarHostState() }
    val list = remember(words) {
        RowList(Narrowed(), scope, { it.message.orEmpty() }) { filter: Narrowed, offset, count ->
            delay(150)
            val found = Samples.songs.filter {
                it.title.contains(filter.text, ignoreCase = true) && it.title.startsWith(filter.letter.orEmpty())
            }
            RowsPage(
                found.drop(offset).take(count),
                more = offset + count < found.size,
                summary = words.count(found.size, "%d song", "%d songs"),
                empty = if (filter.text.isEmpty()) words("No songs here.") else words("Nothing matches “%s”.", filter.text),
            )
        }
    }
    fun tabPlace(each: Tab) = when (each) {
        Tab.Songs -> Place(Entry(each), words("Songs"), R.drawable.ic_search)
        Tab.Now -> Place(Entry(each), words("Now"), R.drawable.ic_note)
        Tab.Queue -> Place(Entry(each), words("Queue"), R.drawable.ic_queue, count = 4)
        Tab.Settings -> Place(Entry(each), words("Settings"), R.drawable.ic_settings)
    }
    AppFrame(
        tabs = Tab.entries.map(::tabPlace),
        entries = listOf(
            Place(Entry(Tab.Songs, Mode.Songs), words("Songs"), R.drawable.ic_search),
            Place(Entry(Tab.Songs, Mode.Artists), words("Artists"), R.drawable.ic_person),
            Place(Entry(Tab.Songs, Mode.Favorites), words("Favorites"), R.drawable.ic_star),
        ) + (Tab.entries - Tab.Songs).map(::tabPlace),
        isShown = { place -> (place.id as Entry).let { it.tab == tab && (it.mode == null || it.mode == mode) } },
        show = { place ->
            val entry = place.id as Entry
            tab = entry.tab
            entry.mode?.let { mode = it }
        },
        notices = notices,
        playerBar = { insets ->
            PlayerBar(Samples.playing, null, { showsPlayer = true }.takeIf { tab != Tab.Now }, insets)
        },
    ) { hasSidebar ->
        when (tab) {
            Tab.Songs -> SongsPage(list, mode, { mode = it }, hasSidebar) { title ->
                scope.launch { notices.show(Notice(words("Queued: %s", title), Notice.Level.Good)) }
            }
            Tab.Now -> TabPage(words("Now")) {
                Column(Modifier.verticalScroll(rememberScrollState()).fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
                    LiveNowCard(Modifier.widthIn(max = 560.dp).padding(16.dp))
                }
            }
            Tab.Queue -> TabPage(words("Queue")) { QueueList() }
            Tab.Settings -> TabPage(words("Settings")) {
                EmptyState(R.drawable.ic_settings, words("Settings"))
            }
        }
    }
    if (showsPlayer) {
        // Over the player bar, and not beside the button that is at the edge of the window.
        Box { Sheet(words("Now Playing"), { showsPlayer = false }) { LiveNowCard() } }
    }
}

@Composable
private fun SongsPage(
    list: RowList<Narrowed, Song>,
    mode: Mode,
    show: (Mode) -> Unit,
    hasSidebar: Boolean,
    queued: (String) -> Unit,
) = TabPage(words("Songs")) {
    var showsExtras by remember { mutableStateOf(false) }
    val isFavorites = mode == Mode.Favorites
    TopTheme(isFavorites) {
        ListWidth(Modifier.weight(1f)) { side ->
            FixedTop(
                list.top,
                top = {
                    Column(
                        Modifier
                            .fillMaxWidth()
                            .background(if (isFavorites) palette.nowSoft else palette.screen)
                            .padding(horizontal = 16.dp + side, vertical = 8.dp),
                        Arrangement.spacedBy(8.dp),
                    ) {
                        if (!hasSidebar) {
                            SegmentSwitch(
                                listOf(
                                    Mode.Songs to words("Songs"),
                                    Mode.Artists to words("Artists"),
                                    Mode.Favorites to words("Favorites"),
                                ),
                                mode, show, starred = Mode.Favorites,
                            )
                        }
                        SearchField(
                            list.filter.text,
                            when (mode) {
                                Mode.Songs -> words("Song title or number")
                                Mode.Artists -> words("Search artists")
                                Mode.Favorites -> words("Search folders")
                            },
                            { text -> list.narrow { it.copy(text = text) } },
                        )
                        if (!isFavorites) {
                            PickerLines(fills = !isWide, switch = { ExtraSwitch(showsExtras, { showsExtras = it }) }) {
                                FilterMenu(
                                    words("All languages"), words("All languages"),
                                    listOf(FilterOption("en", "English (208)")), null, {},
                                )
                                LetterMenu(list.filter.letter, { letter -> list.narrow { it.copy(letter = letter) } })
                            }
                        }
                    }
                },
            ) {
                when (mode) {
                    Mode.Songs -> RowListView(list, R.drawable.ic_search, side = side) { song ->
                        SampleSong(song, showsExtras) { queued(song.title) }
                    }
                    Mode.Artists -> Column(Modifier.verticalScroll(rememberScrollState()).padding(horizontal = side)) {
                        Samples.songs.mapNotNull { it.artist }.distinct().sorted().forEach { artist ->
                            NameRow(NameKind.Artist, artist, words.count(52, "%d song", "%d songs"), {})
                            RowLine()
                        }
                    }
                    Mode.Favorites -> Column(Modifier.padding(horizontal = side)) {
                        listOf("Duets" to 12, "Friday" to 41, "Para cantar em dupla" to 1).forEach { (name, songs) ->
                            NameRow(NameKind.Folder, name, words.count(songs, "%d song", "%d songs"), {})
                            RowLine()
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun SampleSong(song: Song, showsExtras: Boolean, queued: () -> Unit) {
    var isFiling by remember { mutableStateOf(false) }
    SongRow(
        song,
        queue = queued,
        star = { isFiling = true },
        filing = {
            if (isFiling) {
                Sheet(words("Choose a folder"), { isFiling = false }) { SampleFolders(song, { isFiling = false }) }
            }
        },
        video = {},
        extras = if (showsExtras) {
            listOf(
                RowAction(words("Play next"), R.drawable.ic_up),
                RowAction(words("Play now"), R.drawable.ic_play),
            )
        } else {
            emptyList()
        },
    )
}

private fun <T> List<T>.moved(from: Int, to: Int) = toMutableList().apply { add(to, removeAt(from)) }

@Composable
private fun QueueList() {
    var songs by remember { mutableStateOf(Samples.songs.take(4)) }
    var asks by remember { mutableStateOf<Song?>(null) }
    ListWidth { side ->
        Column(Modifier.verticalScroll(rememberScrollState()).padding(horizontal = side)) {
            songs.forEachIndexed { index, song ->
                QueueRow(
                    QueueEntry(song.title, index + 1, song.artist, song.number, "Ana", song.isFavorite),
                    isLast = index == songs.lastIndex,
                    star = {},
                    step = { step ->
                        when (step) {
                            QueueStep.Up -> songs = songs.moved(index, index - 1)
                            QueueStep.Down -> songs = songs.moved(index, index + 1)
                            QueueStep.Remove -> asks = song
                        }
                    },
                )
                RowLine()
            }
            if (songs.isEmpty()) EmptyState(R.drawable.ic_queue, words("The queue is empty."))
        }
    }
    asks?.let { song ->
        Confirm(words("Remove “%s” from the queue?", song.title)) { isSure ->
            if (isSure) songs = songs - song
            asks = null
        }
    }
}
