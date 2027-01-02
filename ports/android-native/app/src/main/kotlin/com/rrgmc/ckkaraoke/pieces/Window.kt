package com.rrgmc.ckkaraoke.pieces

import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.rememberTextMeasurer
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/** A tablet, or a phone on its side. */
val isWide: Boolean
    @Composable get() = LocalWindowInfo.current.containerDpSize.width >= 600.dp

/**
 * Whether the window has the sidebar and the player bar in place of the tabs. That needs a tablet's window: a phone
 * on its side is wide enough and too low, and the largest text needs the width for the lists.
 */
val hasRoomForSidebar: Boolean
    @Composable get() = LocalWindowInfo.current.containerDpSize.let { it.width >= 600.dp && it.height >= 480.dp } &&
        !largeText

/**
 * A list no wider than is easy to read, because a title and its buttons are at the two ends of a row. The
 * [content] is told what is free at each side, and keeps it inside itself: a finger scrolls there too.
 */
@Composable
fun ListWidth(modifier: Modifier = Modifier, content: @Composable (side: Dp) -> Unit) = BoxWithConstraints(modifier) {
    content(((maxWidth - 840.dp) / 2).coerceAtLeast(0.dp))
}

/**
 * The style of names under icons, small enough that the longest of them has one line in [room]. They all
 * have one size. A long name would break inside the word, because five of them leave it less than its width.
 */
@Composable
internal fun nameStyle(names: List<String>, room: Dp): TextStyle {
    // Without the space that the style adds between letters, a long name keeps more of its size.
    val style = MaterialTheme.typography.labelMedium.copy(letterSpacing = 0.sp)
    val measurer = rememberTextMeasurer()
    val longest = names.maxOf { measurer.measure(it, style, maxLines = 1).size.width }
    val share = with(LocalDensity.current) { room.toPx() / longest }.coerceAtMost(1f)
    return style.copy(fontSize = style.fontSize * share)
}
