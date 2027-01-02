package com.rrgmc.ckkaraoke.pieces

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.Layout
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Constraints
import androidx.compose.ui.unit.dp
import com.rrgmc.ckkaraoke.R
import com.rrgmc.ckkaraoke.theme.palette
import com.rrgmc.ckkaraoke.words.words
import kotlin.math.max

/** What a row says about a song. */
data class Song(
    val title: String,
    val artist: String? = null,
    /** The song's number, as the person reads it, such as `#1001`. */
    val number: String? = null,
    val isFavorite: Boolean = false,
) {
    internal val spoken get() = spoken(title, artist, number)
}

/** The narrowest row that has the extra buttons beside the artist. */
private val RoomForExtras = 480.dp

/**
 * A song in a list: the title across the row, and its buttons on the line under it.
 *
 * [queue] is the `+`, and [asking] is what became of the last press on it. [extras] are the steps that only the ⋯
 * above the list shows: *play next* and *play now*. A row offers nothing by a long press, and nothing to TalkBack
 * beside its buttons, so with no [extras] nothing on it can skip the line. [removal] takes the song out of the
 * folder that shows it. [filing] is the open [Sheet] of the [star], which points at it on a tablet.
 *
 * [badge] is the answer to the last press, and takes the place of `+` and the [extras] while it is there. With no
 * [queue], [star] or [video], the app may not do that or the song has none, and the button is not drawn. With a
 * [queueRefusal], `+` stays in its place and says why it can do nothing now.
 */
@Composable
fun SongRow(
    song: Song,
    modifier: Modifier = Modifier,
    badge: RowAnswer? = null,
    queue: (() -> Unit)? = null,
    queueLabel: String = words("Add to queue"),
    asking: ButtonState = ButtonState.Idle,
    queueRefusal: String? = null,
    star: (() -> Unit)? = null,
    filing: @Composable () -> Unit = {},
    video: (() -> Unit)? = null,
    extras: List<RowAction> = emptyList(),
    removal: RowAction? = null,
) {
    Column(modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 8.dp)) {
        Row(
            Modifier.fillMaxWidth().rowWords(song.spoken),
            horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Text(
                song.title,
                Modifier.weight(1f).alignByBaseline(),
                style = MaterialTheme.typography.bodyLarge,
                fontWeight = FontWeight.SemiBold,
            )
            if (song.number != null && !largeText) SongNumber(song.number, Modifier.alignByBaseline())
        }
        DetailsAndButtons({ SongDetails(song) }, isTogether = extras.isEmpty() && !largeText) {
            if (star != null) StarButton(song.isFavorite, star, filing = filing)
            if (video != null) RowButton(words("Find it on YouTube"), R.drawable.ic_video, video)
            if (badge != null) {
                RowBadge(badge)
            } else {
                if (queue != null) {
                    RowButton(
                        queueLabel,
                        R.drawable.ic_plus,
                        queue,
                        queueRefusal?.let { why -> Modifier.semantics { stateDescription = why } } ?: Modifier,
                        ButtonKind.Main,
                        enabled = queueRefusal == null,
                        state = asking,
                    )
                }
                extras.forEach { ActionButton(it) }
            }
            if (removal != null) ActionButton(removal)
        }
    }
}

/** The star, which opens the folders that the song can go in. [what] names the song, where several rows look alike. */
@Composable
internal fun StarButton(
    isFavorite: Boolean,
    open: () -> Unit,
    what: String? = null,
    filing: @Composable () -> Unit = {},
) = Box {
    val label = if (isFavorite) words("In your favorites") else words("Add to favorites")
    RowButton(
        label,
        if (isFavorite) R.drawable.ic_star_on else R.drawable.ic_star,
        open,
        Modifier.semantics { selected = isFavorite },
        if (isFavorite) ButtonKind.Now else ButtonKind.Plain,
        spoken = spoken(label, what),
    )
    filing()
}

/**
 * The second line of a row: the [details], and the [buttons] at the end of it. Unless they stand [isTogether],
 * the buttons have a line of their own in a narrow row, and as many lines as they need.
 */
@Composable
internal fun DetailsAndButtons(
    details: @Composable () -> Unit,
    isTogether: Boolean,
    buttons: @Composable () -> Unit,
) = Layout(
    {
        Box { details() }
        FlowRow(
            // As high with the answer to a press as with the buttons, so that no row moves under a finger.
            Modifier.heightIn(min = maxOf(SmallCircle, badgeHeight)),
            Arrangement.spacedBy(CircleGap, Alignment.End),
            Arrangement.spacedBy(CircleGap),
            Alignment.CenterVertically,
        ) { buttons() }
    },
) { (details, buttons), room ->
    val width = room.maxWidth
    val pressed = buttons.measure(Constraints(maxWidth = width))
    if (isTogether || width >= RoomForExtras.roundToPx()) {
        val said = details.measure(Constraints(maxWidth = max(width - pressed.width - 8.dp.roundToPx(), 0)))
        val height = max(said.height, pressed.height)
        layout(width, height) {
            said.placeRelative(0, (height - said.height) / 2)
            pressed.placeRelative(width - pressed.width, (height - pressed.height) / 2)
        }
    } else {
        val said = details.measure(Constraints(maxWidth = width))
        val gap = if (said.height > 0) 4.dp.roundToPx() else 0
        layout(width, said.height + gap + pressed.height) {
            said.placeRelative(0, 0)
            pressed.placeRelative(width - pressed.width, said.height + gap)
        }
    }
}

/** Under the title. TalkBack has all of it from the title's line. */
@Composable
private fun SongDetails(song: Song) {
    Column(Modifier.clearAndSetSemantics {}) {
        if (largeText && song.number != null) SongNumber(song.number)
        if (!song.artist.isNullOrEmpty()) {
            Text(
                song.artist,
                color = palette.textDim,
                overflow = TextOverflow.Ellipsis,
                maxLines = if (largeText) Int.MAX_VALUE else 1,
                style = MaterialTheme.typography.bodyMedium,
            )
        }
    }
}

@Composable
internal fun SongNumber(number: String, modifier: Modifier = Modifier) {
    Text(number, modifier, color = palette.textDim, style = MaterialTheme.typography.bodyMedium)
}
