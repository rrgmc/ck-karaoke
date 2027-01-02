package com.rrgmc.ckkaraoke.pieces

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.rrgmc.ckkaraoke.R
import com.rrgmc.ckkaraoke.theme.palette
import com.rrgmc.ckkaraoke.words.words

/** What a row says about a song in the queue. */
data class QueueEntry(
    val title: String,
    /** The place, from 1. */
    val place: Int,
    val artist: String? = null,
    /** Such as `#1001`. */
    val number: String? = null,
    /** Who queued it. */
    val by: String? = null,
    val isFavorite: Boolean = false,
) {
    internal val spoken get() = spoken(place.toString(), title, artist, number, by)
}

/** The steps of one song in the queue, in the order of its buttons. */
enum class QueueStep { Up, Down, Remove }

/**
 * A song in the queue: its place, the song, and who queued it. Its buttons move it one place up or down, and
 * remove it. [working] is the step that the unit has not answered yet, which can take seconds. Until then no other
 * step is possible. [refusal] is why nothing is possible now.
 *
 * With no [step], the app may not change the queue, and the row only says something. Whoever takes a [step]
 * asks first before it removes a song. [filing] is the open [Sheet] of the [star].
 */
@Composable
fun QueueRow(
    entry: QueueEntry,
    isLast: Boolean,
    modifier: Modifier = Modifier,
    star: (() -> Unit)? = null,
    filing: @Composable () -> Unit = {},
    step: ((QueueStep) -> Unit)? = null,
    working: QueueStep? = null,
    refusal: String? = null,
) {
    Row(
        modifier.fillMaxWidth().heightIn(min = 60.dp).padding(horizontal = 16.dp, vertical = 8.dp),
        horizontalArrangement = Arrangement.spacedBy(12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        if (!largeText) PlaceNumber(entry.place)
        Column(Modifier.weight(1f)) {
            // At the largest sizes the place leaves too little room beside the title.
            if (largeText) PlaceNumber(entry.place)
            Row(Modifier.fillMaxWidth().rowWords(entry.spoken), Arrangement.spacedBy(8.dp)) {
                Text(
                    entry.title,
                    Modifier.weight(1f).alignByBaseline(),
                    fontWeight = FontWeight.SemiBold,
                    style = MaterialTheme.typography.bodyLarge,
                )
                if (entry.number != null && !largeText) SongNumber(entry.number, Modifier.alignByBaseline())
            }
            DetailsAndButtons({ QueueDetails(entry) }, isTogether = !largeText) {
                // Each names its song for TalkBack, because every row has the same ones.
                if (star != null) StarButton(entry.isFavorite, star, entry.title, filing)
                if (step != null) {
                    queueActions(entry, isLast, step, working, refusal).forEach {
                        ActionButton(it, spoken(it.title, entry.title))
                    }
                }
            }
        }
    }
}

@Composable
@ReadOnlyComposable
private fun queueActions(
    entry: QueueEntry,
    isLast: Boolean,
    step: (QueueStep) -> Unit,
    working: QueueStep?,
    refusal: String?,
): List<RowAction> = QueueStep.entries.map { each ->
    RowAction(
        when (each) {
            QueueStep.Up -> words("Move up")
            QueueStep.Down -> words("Move down")
            QueueStep.Remove -> words("Remove from queue")
        },
        when (each) {
            QueueStep.Up -> R.drawable.ic_up
            QueueStep.Down -> R.drawable.ic_down
            QueueStep.Remove -> R.drawable.ic_close
        },
        isDestructive = each == QueueStep.Remove,
        isEnabled = (working == null || working == each) && entry.can(each, isLast),
        unavailable = refusal,
        state = if (working == each) ButtonState.Working else ButtonState.Idle,
    ) { step(each) }
}

/** The first song cannot move up, and the last one cannot move down. */
internal fun QueueEntry.can(step: QueueStep, isLast: Boolean): Boolean = when (step) {
    QueueStep.Up -> place > 1
    QueueStep.Down -> !isLast
    QueueStep.Remove -> true
}

/** Under the title. TalkBack has all of it from the title's line. */
@Composable
private fun QueueDetails(entry: QueueEntry) {
    Column(Modifier.clearAndSetSemantics {}) {
        if (largeText && entry.number != null) SongNumber(entry.number)
        listOf(entry.artist to palette.textDim, entry.by to palette.actionText).forEach { (text, color) ->
            if (!text.isNullOrEmpty()) {
                Text(
                    text,
                    color = color,
                    maxLines = if (largeText) Int.MAX_VALUE else 1,
                    overflow = TextOverflow.Ellipsis,
                    style = MaterialTheme.typography.bodyMedium,
                )
            }
        }
    }
}

/**
 * A song that somebody asked for: on *My songs* with where it stands, and for the host with who asked, both as
 * [state]. The [actions] withdraw, accept or decline it.
 */
@Composable
fun RequestRow(
    title: String,
    state: String,
    modifier: Modifier = Modifier,
    artist: String? = null,
    actions: List<RowAction> = emptyList(),
) {
    Column(modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 8.dp)) {
        Text(
            title,
            Modifier.fillMaxWidth().rowWords(spoken(title, artist, state)),
            fontWeight = FontWeight.SemiBold,
            style = MaterialTheme.typography.bodyLarge,
        )
        DetailsAndButtons(
            {
                Column(Modifier.clearAndSetSemantics {}) {
                    if (!artist.isNullOrEmpty()) {
                        Text(artist, color = palette.textDim, style = MaterialTheme.typography.bodyMedium)
                    }
                    Text(state, color = palette.actionText, style = MaterialTheme.typography.bodyMedium)
                }
            },
            isTogether = !largeText,
        ) { actions.forEach { ActionButton(it, spoken(it.title, title)) } }
    }
}

/** The heading of one part of a long list or page. */
@Composable
fun ListHead(text: String, modifier: Modifier = Modifier) = Text(
    text,
    modifier.fillMaxWidth().padding(start = 16.dp, end = 16.dp, top = 20.dp, bottom = 6.dp).semantics { heading() },
    color = palette.textDim,
    fontWeight = FontWeight.SemiBold,
    style = MaterialTheme.typography.titleSmall,
)

@Composable
private fun PlaceNumber(place: Int) = Text(
    place.toString(),
    Modifier.widthIn(min = 24.dp.withText()).clearAndSetSemantics {},
    color = palette.textDim,
    textAlign = if (largeText) TextAlign.Start else TextAlign.End,
    style = MaterialTheme.typography.bodyLarge,
)
