package com.rrgmc.ckkaraoke.pieces

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import com.rrgmc.ckkaraoke.R
import com.rrgmc.ckkaraoke.theme.palette
import com.rrgmc.ckkaraoke.words.words

/**
 * What plays, along the bottom of a wide window, always visible. Its ground goes on behind the system's
 * navigation bar. [open] shows the whole card, and [card] is the open [Sheet] of it. Without [open] the button's place stays empty, for the screen that
 * shows the card already.
 *
 * It has no transport: this bar is on every screen, and a press there would stop somebody's song by a slip.
 */
@Composable
fun PlayerBar(
    now: NowPlaying?,
    next: String?,
    open: (() -> Unit)?,
    windowInsets: WindowInsets,
    modifier: Modifier = Modifier,
    card: @Composable () -> Unit = {},
) = BarGround(palette.raised, windowInsets, modifier) {
    // Shortened, so that the bar keeps its height. The card shows the whole of a long title.
    NowPlayingText(now, next, Modifier.weight(1f), maxLines = 1)
    if (now?.position != null) Text(now.position, style = MaterialTheme.typography.displaySmall)
    if (open != null) {
        Box {
            RoundButton(words("Now Playing"), R.drawable.ic_up, open, kind = ButtonKind.Soft, circle = LargeCircle)
            card()
        }
    } else {
        Spacer(Modifier.size(TouchTarget))
    }
}

/** What is said while the unit or the queue manager does not answer. */
sealed interface Gap {
    /** With nothing to report yet. */
    data class Trying(val text: String) : Gap

    data class Lost(val reason: String) : Gap
}

/** What stands in the place of [PlayerBar] while nothing answers. */
@Composable
fun PlayerAwayBar(gap: Gap, windowInsets: WindowInsets, modifier: Modifier = Modifier) = BarGround(
    if (gap is Gap.Lost) palette.alertSoft else palette.raised,
    windowInsets,
    modifier.semantics(mergeDescendants = true) { if (gap is Gap.Lost) liveRegion = LiveRegionMode.Polite },
) {
    when (gap) {
        is Gap.Trying -> {
            CircularProgressIndicator(Modifier.size(20.dp), color = palette.textDim, strokeWidth = 2.dp)
            Text(gap.text, color = palette.textDim, style = MaterialTheme.typography.bodyMedium)
        }
        is Gap.Lost -> {
            Mark(R.drawable.mark_alert, size = 24.dp, tint = palette.alert)
            Text(gap.reason, style = MaterialTheme.typography.bodyLarge)
        }
    }
}

@Composable
private fun BarGround(
    color: Color,
    windowInsets: WindowInsets,
    modifier: Modifier = Modifier,
    content: @Composable RowScope.() -> Unit,
) = Surface(modifier, color = color) {
    Column {
        RowLine()
        Row(
            Modifier
                .fillMaxWidth()
                .windowInsetsPadding(windowInsets)
                .padding(horizontal = 16.dp, vertical = 8.dp)
                .heightIn(min = TouchTarget),
            horizontalArrangement = Arrangement.spacedBy(16.dp),
            verticalAlignment = Alignment.CenterVertically,
            content = content,
        )
    }
}
