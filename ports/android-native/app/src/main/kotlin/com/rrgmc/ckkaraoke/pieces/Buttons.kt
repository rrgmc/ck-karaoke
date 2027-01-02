package com.rrgmc.ckkaraoke.pieces

import androidx.annotation.DrawableRes
import androidx.compose.foundation.background
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonColors
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilledIconButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButtonColors
import androidx.compose.material3.LocalContentColor
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.PlainTooltip
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TooltipAnchorPosition
import androidx.compose.material3.TooltipBox
import androidx.compose.material3.TooltipDefaults
import androidx.compose.material3.minimumInteractiveComponentSize
import androidx.compose.material3.rememberTooltipState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.semantics.ProgressBarRangeInfo
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.progressBarRangeInfo
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Popup
import com.rrgmc.ckkaraoke.R
import com.rrgmc.ckkaraoke.theme.palette
import com.rrgmc.ckkaraoke.words.words
import kotlin.time.Duration.Companion.milliseconds
import kotlinx.coroutines.delay

/** What a button is for, which decides its color. */
enum class ButtonKind {
    /** The one main action of a row or a screen: filled, in the color of the app. */
    Main,

    /** An action on what the button stands beside: a tint of that color. */
    Soft,

    /** Everything else: gray, so that the filled one is seen. */
    Plain,

    /** A switch that is on, such as the star of a favorite: amber. */
    Now,

    /** It removes or ends something: red. */
    Destructive,
}

/** For a button that shares its line with other controls. */
internal val TightPadding = PaddingValues(horizontal = 12.dp, vertical = 8.dp)

/**
 * What became of the last press. A failure also has a sentence, which a [Notice] says: a mark has no room for it,
 * and TalkBack reads the notice.
 */
enum class ButtonState {
    Idle,

    /** The answer is not here yet. A wheel turns in the button, and a press does nothing. */
    Working,

    /** It worked. Whoever shows it takes it back to [Idle]. */
    Done,

    /** It did not work. A press tries again. */
    Failed,
}

internal const val DISABLED = 0.4f

private val ButtonKind.ground: Color
    @Composable @ReadOnlyComposable get() = when (this) {
        ButtonKind.Main -> palette.action
        ButtonKind.Soft -> palette.actionSoft
        ButtonKind.Plain -> palette.surface
        ButtonKind.Now -> palette.nowSoft
        ButtonKind.Destructive -> palette.alertSoft
    }

/** For words. */
private val ButtonKind.ink: Color
    @Composable @ReadOnlyComposable get() = when (this) {
        ButtonKind.Main -> palette.onAction
        ButtonKind.Soft -> palette.actionText
        ButtonKind.Plain -> palette.textDim
        ButtonKind.Now -> palette.now
        ButtonKind.Destructive -> palette.alert
    }

@Composable
@ReadOnlyComposable
internal fun ButtonKind.colors() =
    ButtonColors(ground, ink, ground.copy(alpha = DISABLED), ink.copy(alpha = DISABLED))

@Composable
@ReadOnlyComposable
private fun ButtonKind.iconColors(): IconButtonColors {
    // A mark may be brighter than a word.
    val mark = if (this == ButtonKind.Now) palette.nowMark else ink
    return IconButtonColors(ground, mark, ground.copy(alpha = DISABLED), mark.copy(alpha = DISABLED))
}

/** The colors of a button that has something to say about its last press. */
@Composable
@ReadOnlyComposable
private fun ButtonState.colors(): ButtonColors? = when (this) {
    ButtonState.Idle, ButtonState.Working -> null
    ButtonState.Done -> ButtonColors(palette.goodSoft, palette.good, palette.goodSoft, palette.good)
    ButtonState.Failed -> ButtonColors(palette.alertSoft, palette.alert, palette.alertSoft, palette.alert)
}

/** What stands in the place of a button's word or icon. Nothing does while it is idle. */
@Composable
private fun StateMark(state: ButtonState, size: Dp) {
    when (state) {
        ButtonState.Idle -> {}
        ButtonState.Working -> CircularProgressIndicator(Modifier.size(size), LocalContentColor.current, 2.dp)
        ButtonState.Done -> Icon(painterResource(R.drawable.ic_check), null, Modifier.size(size))
        ButtonState.Failed -> Icon(painterResource(R.drawable.mark_alert), null, Modifier.size(size))
    }
}

/** TalkBack's words for [state]. Android has its own for a button that works. */
@Composable
private fun Modifier.says(state: ButtonState): Modifier {
    val done = words("done")
    return when (state) {
        ButtonState.Idle, ButtonState.Failed -> this
        ButtonState.Working -> semantics { progressBarRangeInfo = ProgressBarRangeInfo.Indeterminate }
        ButtonState.Done -> semantics { stateDescription = done }
    }
}

private fun (() -> Unit).unless(isWorking: Boolean): () -> Unit = if (isWorking) ({}) else this

/**
 * A button with a word. The one button of a screen fills the width: `Modifier.fillMaxWidth()`. An [icon] stands
 * before the word. Unless the [state] is idle, a mark stands in the place of both.
 */
@Composable
fun CkButton(
    text: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    kind: ButtonKind = ButtonKind.Soft,
    enabled: Boolean = true,
    state: ButtonState = ButtonState.Idle,
    @DrawableRes icon: Int? = null,
    interactionSource: MutableInteractionSource? = null,
    contentPadding: PaddingValues = ButtonDefaults.ContentPadding,
) {
    Button(
        onClick.unless(state == ButtonState.Working),
        modifier.says(state),
        enabled,
        shape = FieldShape,
        colors = state.colors() ?: kind.colors(),
        contentPadding = contentPadding,
        interactionSource = interactionSource,
    ) {
        Box(contentAlignment = Alignment.Center) {
            // They stay there, unseen, so that the button keeps its size and its name.
            Row(
                Modifier.alpha(if (state == ButtonState.Idle) 1f else 0f),
                Arrangement.spacedBy(8.dp),
                Alignment.CenterVertically,
            ) {
                if (icon != null) Mark(icon, size = 16.dp)
                Text(text, textAlign = TextAlign.Center)
            }
            StateMark(state, 20.dp)
        }
    }
}

/**
 * How wide a round button is drawn, and the space between two of them.
 *
 * **It is the same at every text size**, and so is the mark in it. The mark is a shape, which larger text does
 * not make clearer, and a larger circle would take the room that the larger words need.
 */
internal val SmallCircle = 34.dp
internal val CircleGap = 6.dp

/** The player's round buttons, which have the room. */
internal val LargeCircle = 40.dp

/** The mark in a round button. */
@Composable
internal fun ButtonMark(@DrawableRes icon: Int, tint: Color, circle: Dp = SmallCircle) =
    Icon(painterResource(icon), contentDescription = null, Modifier.size(circle / 2 + 1.dp), tint)

/**
 * A round button that is an icon alone, with an area of its own around it. [label] is what a long press or a
 * pointer shows, and what TalkBack says. [spoken] says more to TalkBack, where several rows have the same
 * button. For several side by side, see [RowButton].
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun RoundButton(
    label: String,
    @DrawableRes icon: Int,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    kind: ButtonKind = ButtonKind.Plain,
    enabled: Boolean = true,
    state: ButtonState = ButtonState.Idle,
    interactionSource: MutableInteractionSource? = null,
    spoken: String = label,
    circle: Dp = SmallCircle,
) {
    val colors = state.colors()?.let {
        IconButtonColors(it.containerColor, it.contentColor, it.disabledContainerColor, it.disabledContentColor)
    }
    TooltipBox(
        TooltipDefaults.rememberTooltipPositionProvider(TooltipAnchorPosition.Above),
        tooltip = { PlainTooltip { Text(label) } },
        state = rememberTooltipState(),
    ) {
        FilledIconButton(
            onClick.unless(state == ButtonState.Working),
            modifier
                .semantics { contentDescription = spoken }
                .says(state)
                // It is drawn smaller than the area that answers a finger.
                .minimumInteractiveComponentSize()
                .size(circle),
            enabled,
            colors = colors ?: kind.iconColors(),
            interactionSource = interactionSource,
        ) {
            if (state == ButtonState.Idle) {
                ButtonMark(icon, LocalContentColor.current, circle)
            } else {
                StateMark(state, circle / 2 + 1.dp)
            }
        }
    }
}

/**
 * One of several round buttons side by side, [CircleGap] apart. It takes no more room than its circle.
 *
 * **The areas that answer a finger never lie over each other.** Compose gives a small control the touches
 * around it, up to [TouchTarget], and gives one between two controls to the nearer of them. So each area is as
 * large as the row allows.
 *
 * A list draws many of these. So this is one node with no tooltip of Material's: the [label] that a long
 * press shows is composed when it is wanted.
 */
@Composable
fun RowButton(
    label: String,
    @DrawableRes icon: Int,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    kind: ButtonKind = ButtonKind.Plain,
    enabled: Boolean = true,
    state: ButtonState = ButtonState.Idle,
    spoken: String = label,
) {
    var showsLabel by remember { mutableStateOf(false) }
    // The app's color means that it can be pressed, so one that cannot is gray.
    val colors = (if (enabled) kind else ButtonKind.Plain).iconColors()
    val stateColors = state.colors()
    val ground = stateColors?.containerColor ?: if (enabled) colors.containerColor else colors.disabledContainerColor
    val ink = stateColors?.contentColor ?: if (enabled) colors.contentColor else colors.disabledContentColor
    Box(
        modifier
            .semantics {
                contentDescription = spoken
                role = Role.Button
            }
            .says(state)
            .size(SmallCircle)
            .clip(CircleShape)
            .background(ground)
            .combinedClickable(
                enabled,
                onLongClick = { showsLabel = true },
                onClick = onClick.unless(state == ButtonState.Working),
            ),
        Alignment.Center,
    ) {
        if (state == ButtonState.Idle) {
            ButtonMark(icon, ink)
        } else {
            CompositionLocalProvider(LocalContentColor provides ink) { StateMark(state, SmallCircle / 2 + 1.dp) }
        }
        if (showsLabel) ButtonLabel(label) { showsLabel = false }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun ButtonLabel(label: String, close: () -> Unit) {
    LaunchedEffect(Unit) {
        delay(1_500.milliseconds)
        close()
    }
    Popup(TooltipDefaults.rememberTooltipPositionProvider(TooltipAnchorPosition.Above), close) {
        Surface(
            shape = FieldShape,
            color = MaterialTheme.colorScheme.inverseSurface,
            contentColor = MaterialTheme.colorScheme.inverseOnSurface,
        ) { Text(label, Modifier.padding(10.dp, 6.dp), style = MaterialTheme.typography.bodyMedium) }
    }
}

/**
 * Disables a control that the unit refuses, and says why under it.
 *
 * The control stays in its place. One that came and went with each song would have no visible cause.
 */
@Composable
fun Unavailable(
    reason: String?,
    modifier: Modifier = Modifier,
    control: @Composable (enabled: Boolean) -> Unit,
) {
    Column(modifier) {
        control(reason == null)
        if (reason != null) {
            Text(
                reason,
                // Off the area of the control above it, which a touch could otherwise miss at the edge.
                Modifier.padding(top = 2.dp),
                color = palette.textDim,
                style = MaterialTheme.typography.bodyMedium,
            )
        }
    }
}
