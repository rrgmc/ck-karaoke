package com.rrgmc.ckkaraoke.pieces

import androidx.annotation.DrawableRes
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.size
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.LocalContentColor
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.unit.dp
import com.rrgmc.ckkaraoke.R
import com.rrgmc.ckkaraoke.words.words
import kotlin.time.Duration.Companion.milliseconds
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

internal class TransportItem(val title: String, @param:DrawableRes val icon: Int, val action: PlayerAction)

/** How long an answer may take before a wheel shows that the app waits for it. Most come sooner. */
private val WheelAfter = 400.milliseconds

/**
 * Pause, next, skip, stop and repeat, as equal tiles with their names. Pause is filled, as the one that somebody
 * reaches for in a hurry. Without [hasNext] the unit is driven by a queue manager, which has its own *next*.
 */
@Composable
fun TransportTiles(
    act: PlayerHandler,
    modifier: Modifier = Modifier,
    hasNext: Boolean = true,
    refusal: String? = null,
) = BoxWithConstraints(modifier) {
    val items = listOfNotNull(
        TransportItem(words("Pause"), R.drawable.ic_pause, PlayerAction.Pause),
        TransportItem(words("Next"), R.drawable.ic_next, PlayerAction.Next).takeIf { hasNext },
        TransportItem(words("Skip"), R.drawable.ic_skip, PlayerAction.Skip),
        TransportItem(words("Stop"), R.drawable.ic_stop, PlayerAction.Stop),
        TransportItem(words("Repeat"), R.drawable.ic_repeat, PlayerAction.Repeat),
    )
    val gap = 6.dp
    val inARow = if (largeText) (items.size + 1) / 2 else items.size
    val style = nameStyle(items.map { it.title }, room = (maxWidth - gap * (inARow - 1)) / inARow - 6.dp)
    val scope = rememberCoroutineScope()
    // The press that the unit has not answered for a while.
    var waiting by remember { mutableStateOf<PlayerAction?>(null) }
    Column(verticalArrangement = Arrangement.spacedBy(gap)) {
        items.chunked(inARow).forEach { line ->
            Row(horizontalArrangement = Arrangement.spacedBy(gap)) {
                line.forEach { item ->
                    Tile(item, style, waiting == item.action, refusal, Modifier.weight(1f)) {
                        scope.launch {
                            val wheel = launch {
                                delay(WheelAfter)
                                waiting = item.action
                            }
                            act(item.action)
                            wheel.cancel()
                            if (waiting == item.action) waiting = null
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun Tile(
    item: TransportItem,
    style: TextStyle,
    isWaiting: Boolean,
    refusal: String?,
    modifier: Modifier,
    press: () -> Unit,
) = Button(
    { if (!isWaiting) press() },
    modifier.refused(refusal),
    enabled = refusal == null,
    shape = MaterialTheme.shapes.large,
    colors = (if (item.action == PlayerAction.Pause) ButtonKind.Main else ButtonKind.Soft).colors(),
    contentPadding = PaddingValues(horizontal = 2.dp, vertical = 10.dp),
) {
    Column(
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        Box(Modifier.size(24.dp.withText()), Alignment.Center) {
            if (isWaiting) {
                CircularProgressIndicator(Modifier.size(20.dp), LocalContentColor.current, 2.dp)
            } else {
                Mark(item.icon, size = 24.dp)
            }
        }
        Text(item.title, maxLines = 1, softWrap = false, style = style)
    }
}

/** Says [why] a control does nothing now. */
internal fun Modifier.refused(why: String?): Modifier =
    if (why == null) this else semantics { stateDescription = why }
