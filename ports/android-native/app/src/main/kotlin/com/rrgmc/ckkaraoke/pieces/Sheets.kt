package com.rrgmc.ckkaraoke.pieces

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.SheetValue
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.rememberBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.paneTitle
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.IntRect
import androidx.compose.ui.unit.IntSize
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Popup
import androidx.compose.ui.window.PopupPositionProvider
import androidx.compose.ui.window.PopupProperties
import com.rrgmc.ckkaraoke.theme.palette
import com.rrgmc.ckkaraoke.words.words
import kotlin.math.max

/**
 * What stands over the screen for one thing, such as the folders of a song. On a phone it comes up from the
 * bottom. In a wide window it points at the control that opened it, which is the box that this is composed in.
 *
 * It is there for as long as it is composed. [name] is what TalkBack says when it comes.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun Sheet(name: String, close: () -> Unit, content: @Composable () -> Unit) {
    if (isWide) {
        Popover(name, close, content)
    } else {
        ModalBottomSheet(
            close,
            Modifier.semantics { paneTitle = name },
            sheetState = rememberBottomSheetState(SheetValue.Hidden, setOf(SheetValue.Hidden, SheetValue.Expanded)),
            containerColor = palette.raised,
        ) {
            Box(
                Modifier
                    .verticalScroll(rememberScrollState())
                    .padding(start = 16.dp, end = 16.dp, bottom = 16.dp),
            ) { content() }
        }
    }
}

/**
 * Under or over the box that it is composed in, where there is room, and with its end at the end of that box.
 * Material's menu cannot hold every piece: it asks its parts for their size, and Compose ends the app when it asks a
 * `BoxWithConstraints`, such as the one in [TransportTiles].
 */
@Composable
private fun Popover(name: String, close: () -> Unit, content: @Composable () -> Unit) {
    val margin = with(LocalDensity.current) { 8.dp.roundToPx() }
    val place = remember(margin) { Beside(margin) }
    Popup(place, close, PopupProperties(focusable = true)) {
        Surface(
            Modifier.width(360.dp).semantics { paneTitle = name },
            shape = MaterialTheme.shapes.large,
            color = palette.raised,
            shadowElevation = 6.dp,
        ) {
            Box(Modifier.verticalScroll(rememberScrollState()).padding(16.dp)) { content() }
        }
    }
}

/** Where a [Popover] goes, beside the control and inside the window. */
internal class Beside(private val margin: Int) : PopupPositionProvider {
    override fun calculatePosition(
        anchorBounds: IntRect,
        windowSize: IntSize,
        layoutDirection: LayoutDirection,
        popupContentSize: IntSize,
    ): IntOffset {
        val x = if (layoutDirection == LayoutDirection.Ltr) {
            anchorBounds.right - popupContentSize.width
        } else {
            anchorBounds.left
        }
        val lastX = windowSize.width - popupContentSize.width - margin
        val lastY = windowSize.height - popupContentSize.height - margin
        val over = anchorBounds.top - popupContentSize.height
        val y = when {
            anchorBounds.bottom <= lastY -> anchorBounds.bottom
            over >= margin -> over
            else -> lastY
        }
        return IntOffset(x.coerceIn(margin, max(margin, lastX)), y.coerceAtLeast(margin))
    }
}

/**
 * Asks [question] before something that cannot be taken back, such as *Remove “…” from the queue?*. [answer] hears
 * false for *Cancel*, for the way back and for a touch beside it.
 */
@Composable
fun Confirm(question: String, answer: (Boolean) -> Unit) = AlertDialog(
    onDismissRequest = { answer(false) },
    confirmButton = { CkButton(words("OK"), { answer(true) }, kind = ButtonKind.Main) },
    dismissButton = { CkButton(words("Cancel"), { answer(false) }, kind = ButtonKind.Plain) },
    text = { Text(question, color = palette.text, style = MaterialTheme.typography.bodyLarge) },
)
