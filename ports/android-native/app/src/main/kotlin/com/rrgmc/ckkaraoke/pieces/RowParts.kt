package com.rrgmc.ckkaraoke.pieces

import androidx.annotation.DrawableRes
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.rrgmc.ckkaraoke.theme.palette

/** What TalkBack says for a row: every part that is there. */
internal fun spoken(vararg parts: String?): String =
    parts.filterNot { it.isNullOrEmpty() }.joinToString(", ")

/**
 * One thing to do with a row, as a round button. What the app may not do at all is not in a row's list, so nobody is
 * shown it. [unavailable] is for one that is refused now, and says why. [isEnabled] is false for one that can do
 * nothing here, where the row itself shows why: the first song cannot move up.
 */
class RowAction(
    val title: String,
    @param:DrawableRes val icon: Int,
    val isDestructive: Boolean = false,
    val isEnabled: Boolean = true,
    val unavailable: String? = null,
    val state: ButtonState = ButtonState.Idle,
    val perform: () -> Unit = {},
) {
    internal val canPerform get() = isEnabled && unavailable == null
}

/** One stop for TalkBack, with everything the row says. What the row offers, its buttons offer. */
internal fun Modifier.rowWords(spoken: String): Modifier = clearAndSetSemantics { contentDescription = spoken }

/** A [RowAction] as a button of its row. */
@Composable
internal fun ActionButton(action: RowAction, spoken: String = action.title) = RowButton(
    action.title,
    action.icon,
    action.perform,
    action.unavailable?.let { why -> Modifier.semantics { stateDescription = why } } ?: Modifier,
    if (action.isDestructive) ButtonKind.Destructive else ButtonKind.Soft,
    action.canPerform,
    action.state,
    spoken,
)

/** The answer to a press, in the place of the row's buttons. */
data class RowAnswer(val text: String, val level: Level = Level.Good) {
    /** [Plain] is for one that was sent, and that the unit did not confirm. */
    enum class Level { Plain, Good, Now, Alert }

    companion object {
        /** How long it stays before the buttons come back. Whoever shows it takes it away. */
        const val MILLISECONDS = 3_000L
    }
}

@Composable
internal fun RowBadge(answer: RowAnswer, modifier: Modifier = Modifier) {
    val isRefusal = answer.level == RowAnswer.Level.Alert
    val (ground, ink) = when (answer.level) {
        RowAnswer.Level.Plain -> palette.surface to palette.textDim
        RowAnswer.Level.Good -> palette.goodSoft to palette.good
        RowAnswer.Level.Now -> palette.nowSoft to palette.now
        RowAnswer.Level.Alert -> palette.alertSoft to palette.alert
    }
    Surface(
        // The button beside it then keeps the whole width that answers a finger.
        modifier.padding(start = 1.dp).semantics { liveRegion = LiveRegionMode.Polite },
        shape = MaterialTheme.shapes.large,
        color = ground,
        contentColor = ink,
    ) {
        Text(
            answer.text,
            Modifier
                .widthIn(max = 116.dp.withText())
                // Two small lines are then as high as a button, and the row does not move.
                .padding(horizontal = 12.dp, vertical = if (isRefusal) 1.dp else BadgePadding),
            maxLines = 2,
            overflow = TextOverflow.Ellipsis,
            textAlign = TextAlign.Center,
            // A refusal is a sentence. In two small lines, it leaves room for the artist.
            style = with(MaterialTheme.typography) {
                if (isRefusal) labelMedium else labelLarge
            },
        )
    }
}

private val BadgePadding = 5.dp

/** How high a [RowBadge] of one line is. */
internal val badgeHeight: Dp
    @Composable @ReadOnlyComposable
    get() = with(LocalDensity.current) { MaterialTheme.typography.labelLarge.lineHeight.toDp() } + BadgePadding * 2
