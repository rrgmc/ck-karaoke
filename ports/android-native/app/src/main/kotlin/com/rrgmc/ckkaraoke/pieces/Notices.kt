package com.rrgmc.ckkaraoke.pieces

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Snackbar
import androidx.compose.material3.SnackbarDefaults
import androidx.compose.material3.SnackbarDuration
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.SnackbarVisuals
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.dp
import com.rrgmc.ckkaraoke.R
import com.rrgmc.ckkaraoke.theme.DarkPalette
import com.rrgmc.ckkaraoke.theme.LightPalette
import com.rrgmc.ckkaraoke.theme.palette

/**
 * What just happened, in a sentence. It is a snackbar, and goes away by itself. [action] is the word on its
 * button.
 */
data class Notice(val text: String, val level: Level = Level.Plain, val action: String? = null) : SnackbarVisuals {
    enum class Level { Plain, Good, Now, Alert }

    override val message get() = text
    override val actionLabel get() = action
    override val withDismissAction get() = false

    /** Four seconds, and ten with a button, or longer when the person asked Android for more time. */
    override val duration get() = if (action == null) SnackbarDuration.Short else SnackbarDuration.Long
}

/** Shows [notice] now, in the place of the one that is there. */
suspend fun SnackbarHostState.show(notice: Notice) {
    currentSnackbarData?.dismiss()
    showSnackbar(notice)
}

/** For a `Scaffold`'s `snackbarHost`, which keeps it above the navigation bar. */
@Composable
fun NoticeHost(state: SnackbarHostState, modifier: Modifier = Modifier) {
    SnackbarHost(state, modifier) { data ->
        NoticeSnackbar(
            data.visuals as? Notice ?: Notice(data.visuals.message), Modifier.padding(12.dp), data::performAction,
        )
    }
}

/** A snackbar is dark on a light screen and light on a dark one, so its colors are the other set's. */
@Composable
fun NoticeSnackbar(notice: Notice, modifier: Modifier = Modifier, act: () -> Unit = {}) {
    val colors = if (palette === LightPalette) DarkPalette else LightPalette
    val edge = when (notice.level) {
        Notice.Level.Plain -> null
        Notice.Level.Good -> colors.good
        Notice.Level.Now -> colors.nowMark
        Notice.Level.Alert -> colors.alert
    }
    // A mark as well as a color for the two that matter most.
    val mark = when (notice.level) {
        Notice.Level.Good -> R.drawable.ic_check
        Notice.Level.Alert -> R.drawable.mark_alert
        else -> null
    }
    Snackbar(
        if (edge == null) modifier else modifier.border(BorderStroke(1.dp, edge), SnackbarDefaults.shape),
        action = notice.action?.let { word ->
            { TextButton(act, colors = ButtonDefaults.textButtonColors(contentColor = colors.action)) { Text(word) } }
        },
        // Larger text leaves a sentence no room beside the button.
        actionOnNewLine = LocalDensity.current.fontScale > 1.2f,
        containerColor = if (notice.level == Notice.Level.Alert) colors.alertSoft else colors.raised,
        contentColor = colors.text,
    ) {
        Row(
            // Material leaves less, which is tight around several lines.
            Modifier.padding(vertical = 6.dp),
            horizontalArrangement = Arrangement.spacedBy(12.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            if (mark != null && edge != null) Mark(mark, tint = edge)
            Text(notice.text, style = MaterialTheme.typography.bodyMedium)
        }
    }
}

/**
 * A line across the top of the screen that stays for as long as it is true: the demo, or a newer version.
 *
 * **The unit being away is no banner.** A [Notice] says it once, and the buttons that need the unit are gray.
 */
@Composable
fun Banner(text: String, modifier: Modifier = Modifier, actions: List<BannerAction> = emptyList()) = Surface(
    modifier.fillMaxWidth(),
    color = palette.nowSoft,
    contentColor = palette.now,
) {
    FlowRow(
        Modifier.padding(horizontal = 16.dp, vertical = 6.dp),
        horizontalArrangement = Arrangement.spacedBy(8.dp),
        itemVerticalAlignment = Alignment.CenterVertically,
    ) {
        Text(
            text,
            // So that a short sentence has its buttons beside it. A long one is over them, and so is one with
            // more buttons than fit beside it.
            (if (actions.size > 2) Modifier.fillMaxWidth() else Modifier.weight(1f).widthIn(min = 180.dp.withText()))
                .padding(vertical = 6.dp),
            style = MaterialTheme.typography.bodyMedium,
        )
        actions.forEach { action ->
            CkButton(
                action.title,
                action.perform,
                kind = if (action.isMain) ButtonKind.Main else ButtonKind.Plain,
                contentPadding = TightPadding,
            )
        }
    }
}

class BannerAction(val title: String, val isMain: Boolean = false, val perform: () -> Unit)
