package com.rrgmc.ckkaraoke.lists

import androidx.annotation.DrawableRes
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.rrgmc.ckkaraoke.R
import com.rrgmc.ckkaraoke.pieces.EmptyState
import com.rrgmc.ckkaraoke.pieces.Offer
import com.rrgmc.ckkaraoke.pieces.RowLine
import com.rrgmc.ckkaraoke.pieces.TouchTarget
import com.rrgmc.ckkaraoke.theme.palette
import com.rrgmc.ckkaraoke.words.words

/** How far before the end the next page is read, so that nobody meets the end. */
private const val AHEAD = 15

/**
 * The rows of one list, the count above them, and what an empty list says. It reads on by itself. [side] is the free
 * room beside the rows of a wide window, where a finger scrolls too. See [ListWidth].
 *
 * **It reads nothing that changes with every row that goes by**, so a scroll composes the new rows alone.
 */
@Composable
fun <Row> RowListView(
    list: RowList<*, Row>,
    @DrawableRes emptyIcon: Int,
    modifier: Modifier = Modifier,
    side: Dp = 0.dp,
    row: @Composable (Row) -> Unit,
) {
    val focus = LocalFocusManager.current
    LaunchedEffect(list) { list.start() }
    // The keyboard goes away when somebody looks through the rows.
    LaunchedEffect(list) {
        snapshotFlow { list.scroll.isScrollInProgress }.collect { isScrolling -> if (isScrolling) focus.clearFocus() }
    }
    LazyColumn(modifier.fillMaxSize(), list.scroll, PaddingValues(horizontal = side)) {
        item(contentType = "head") { Head(list, emptyIcon) }
        // By place and not by number: a list that is read again may have moved a song.
        items(list.rows.size, contentType = { "row" }) { index ->
            if (index >= list.rows.size - AHEAD) LaunchedEffect(list.rows.size) { list.more() }
            list.rows.getOrNull(index)?.let { row(it) }
            RowLine()
        }
        item(contentType = "end") { End(list) }
    }
}

/** The count, or why there is nothing. */
@Composable
private fun Head(list: RowList<*, *>, @DrawableRes emptyIcon: Int) {
    val page = list.page ?: return
    if (list.rows.isNotEmpty()) {
        Text(
            page.summary,
            Modifier.padding(start = 16.dp, end = 16.dp, top = 6.dp, bottom = 4.dp),
            color = palette.textDim,
            style = MaterialTheme.typography.bodyMedium,
        )
    } else if (list.failure == null) {
        EmptyState(emptyIcon, page.empty)
    }
}

@Composable
private fun End(list: RowList<*, *>) {
    val failure = list.failure
    if (failure != null) {
        EmptyState(
            R.drawable.mark_alert,
            failure,
            offer = Offer(words("Refresh")) { if (list.rows.isEmpty()) list.again() else list.more() },
        )
    } else if (list.page == null || list.page?.more == true) {
        Box(Modifier.fillMaxWidth().heightIn(min = TouchTarget).padding(8.dp), Alignment.Center) {
            CircularProgressIndicator()
        }
    }
}
