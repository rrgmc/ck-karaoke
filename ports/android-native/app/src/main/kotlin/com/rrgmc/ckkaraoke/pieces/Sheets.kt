package com.rrgmc.ckkaraoke.pieces

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.SheetValue
import androidx.compose.material3.Text
import androidx.compose.material3.rememberBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.paneTitle
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import com.rrgmc.ckkaraoke.theme.palette
import com.rrgmc.ckkaraoke.words.words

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
        DropdownMenu(true, close, Modifier.semantics { paneTitle = name }, containerColor = palette.raised) {
            Box(Modifier.width(360.dp).padding(horizontal = 16.dp, vertical = 8.dp)) { content() }
        }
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
