package com.rrgmc.ckkaraoke.lists

import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.runtime.Stable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.Saver
import androidx.compose.runtime.saveable.listSaver
import androidx.compose.runtime.setValue
import com.rrgmc.ckkaraoke.pieces.TopScroll
import com.rrgmc.ckkaraoke.pieces.show
import kotlin.coroutines.cancellation.CancellationException
import kotlin.math.max
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.launch

/** A part of a list, and what is said around it. */
data class RowsPage<Row>(
    val rows: List<Row>,
    /** Whether the list goes on after these. */
    val more: Boolean,
    /** Over the rows, such as `12 songs`. */
    val summary: String = "",
    /** Why there are no rows. */
    val empty: String = "",
)

/** Where somebody is in a list: the first row on the screen, and how far it is scrolled away. */
data class ListPlace(val row: Int, val offset: Int) {
    companion object {
        /** For `rememberSaveable`, or any other store that outlives the process. */
        val saver: Saver<ListPlace, Any> = listSaver({ listOf(it.row, it.offset) }, { ListPlace(it[0], it[1]) })
    }
}

/**
 * One list of songs, artists or folders: what narrows it, the rows read so far, and the row at the top. [Filter] is
 * any value with an equality of its own.
 *
 * **A newer request always wins.** One question is out at a time. When its answer comes and the filter has changed
 * since, the answer is dropped and the newest question is asked. So a list never shows an older answer over a newer
 * one, and a fast typist never builds up a line of questions.
 *
 * It lives longer than the screen that shows it, so a turned phone keeps the rows and the place.
 */
@Stable
class RowList<Filter, Row>(
    filter: Filter,
    private val scope: CoroutineScope,
    /** What is said about a failure of [read]. */
    private val sentence: (Throwable) -> String,
    /** Answers at most this many rows from an offset on. */
    private val read: suspend (filter: Filter, offset: Int, count: Int) -> RowsPage<Row>,
) {
    var filter by mutableStateOf(filter)
        private set
    var rows by mutableStateOf<List<Row>>(emptyList())
        private set

    /** The newest answer, for what stands around the rows. */
    var page by mutableStateOf<RowsPage<Row>?>(null)
        private set

    /** Why the last question failed. The rows read before it are still there. */
    var failure by mutableStateOf<String?>(null)
        private set

    /** Where the list is scrolled to. What is said above the first row is one item, so row 0 is item 1. */
    val scroll = LazyListState()

    /** How much of what stands above the list is scrolled away, in a window with no room for it. */
    val top = TopScroll()

    /** Counts the questions, so that an answer knows whether it is still wanted. */
    private var turn = 0
    private var wanted: Question? = null
    private var isReading = false
    private var isReadingOn = false

    /** How many rows to ask for, and the place to go to when they are there. */
    private class Question(val rows: Int, val place: ListPlace?)

    /** The place to return to. */
    val place: ListPlace
        get() = when (val item = scroll.firstVisibleItemIndex) {
            0 -> ListPlace(0, 0)
            else -> ListPlace(item - 1, scroll.firstVisibleItemScrollOffset)
        }

    /** Goes to the first row, with everything that stands above it. */
    fun toTop() {
        top.show()
        scroll.requestScrollToItem(0)
    }

    /** Shows the rows for another filter, from the first one on. */
    fun narrow(change: (Filter) -> Filter) {
        val changed = change(filter)
        if (changed == filter) return
        filter = changed
        toTop()
        ask()
    }

    /** Reads the first rows, if nothing was read yet. */
    fun start() {
        if (page == null && !isReading) ask()
    }

    /** Reads the rows again that are there now, because the songs changed. */
    fun again() = ask(rows.size)

    /** Goes back to where somebody was. The rows down to it are read at once, and a page after it. */
    fun restore(filter: Filter, place: ListPlace) {
        this.filter = filter
        ask(place.row + PAGE, place)
    }

    private fun ask(rows: Int = 0, place: ListPlace? = null) {
        turn += 1
        wanted = Question(max(rows, PAGE), place)
        if (isReading) return
        isReading = true
        scope.launch {
            try {
                answerNewest()
            } finally {
                isReading = false
            }
        }
    }

    private suspend fun answerNewest() {
        while (true) {
            val question = wanted ?: return
            wanted = null
            val mine = turn
            val answer = answer(0, question.rows) { mine == turn } ?: continue
            rows = answer.rows
            val place = question.place
            when {
                // The first row is the top of the list, with everything above it.
                place != null && place.row in rows.indices && place != ListPlace(0, 0) ->
                    scroll.requestScrollToItem(place.row + 1, place.offset)
                this.place.row >= rows.size -> scroll.requestScrollToItem(0)
            }
        }
    }

    /** Reads the next page, when the rows near the end appear. */
    fun more() {
        if (page?.more != true || isReadingOn || isReading) return
        isReadingOn = true
        val mine = turn
        scope.launch {
            try {
                answer(rows.size, PAGE) { mine == turn }?.let { rows += it.rows }
            } finally {
                isReadingOn = false
            }
        }
    }

    /** The answer, if it came and [isWanted] still. */
    private suspend fun answer(offset: Int, count: Int, isWanted: () -> Boolean): RowsPage<Row>? = try {
        read(filter, offset, count).takeIf { isWanted() }?.also {
            failure = null
            page = it
        }
    } catch (stopped: CancellationException) {
        throw stopped
    } catch (error: Exception) {
        if (isWanted()) failure = sentence(error)
        null
    }

    companion object {
        /** How many rows one question reads. */
        const val PAGE = 60
    }
}
