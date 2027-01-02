package com.rrgmc.ckkaraoke.pieces

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.rrgmc.ckkaraoke.R
import com.rrgmc.ckkaraoke.theme.palette
import com.rrgmc.ckkaraoke.words.words
import kotlinx.coroutines.launch

/** The key, the tempo, the three levels and the guide melody, each on a line of its own. */
@Composable
internal fun MixerRows(mixer: Mixer, act: PlayerHandler, refusal: String?) {
    val scope = rememberCoroutineScope()
    StepRow(
        words("Key"), mixer.key, mixer.steps, refusal, act,
        step = { PlayerAction.Key(it) },
        reset = PlayerAction.KeyReset,
    )
    StepRow(
        words("Tempo"), mixer.tempo, mixer.steps, refusal, act,
        step = { PlayerAction.Tempo(it) },
        reset = PlayerAction.TempoReset,
    )
    LevelRow(words("Song"), mixer.song, refusal) { scope.launch { act(PlayerAction.Song(it)) } }
    LevelRow(words("Mic"), mixer.mic, refusal) { scope.launch { act(PlayerAction.Mic(it)) } }
    LevelRow(words("Echo"), mixer.echo, refusal) { scope.launch { act(PlayerAction.Echo(it)) } }
    MelodyRow(act, refusal)
}

/** A name, and its control at the other end, or under it where the two do not fit on one line. */
@Composable
private fun ControlRow(label: String, control: @Composable () -> Unit) {
    RowLine()
    FlowRow(
        Modifier.fillMaxWidth().padding(vertical = 4.dp),
        horizontalArrangement = Arrangement.SpaceBetween,
        itemVerticalAlignment = Alignment.CenterVertically,
    ) {
        ControlLabel(label, Modifier.padding(end = 12.dp))
        control()
    }
}

@Composable
private fun ControlLabel(text: String, modifier: Modifier = Modifier) {
    Text(text, modifier, fontWeight = FontWeight.Medium, style = MaterialTheme.typography.bodyLarge)
}

/** A number as the person reads it: `+2`, `0` or `-1`. */
internal fun signed(value: Int): String = if (value > 0) "+$value" else "$value"

/** The key or the tempo, with the way back to zero beside it while there is one. */
@Composable
private fun StepRow(
    label: String,
    value: Int,
    steps: IntRange,
    refusal: String?,
    act: PlayerHandler,
    step: (Int) -> PlayerAction,
    reset: PlayerAction,
) {
    val scope = rememberCoroutineScope()
    fun send(action: PlayerAction) {
        scope.launch { act(action) }
    }
    ControlRow(label) {
        FlowRow(
            horizontalArrangement = Arrangement.spacedBy(8.dp, Alignment.End),
            itemVerticalAlignment = Alignment.CenterVertically,
        ) {
            val back = words("reset")
            // It keeps its place at zero, or the label would move with the first step.
            CkButton(
                back,
                { send(reset) },
                Modifier.semantics { contentDescription = "$label, $back" }.refused(refusal),
                ButtonKind.Plain,
                enabled = refusal == null && value != 0,
                contentPadding = TightPadding,
            )
            StepPill(
                label, signed(value), canGoDown = value > steps.first, canGoUp = value < steps.last, refusal,
            ) { send(step(it)) }
        }
    }
}

/**
 * A volume or the echo: the same pill, with a bar under the value that shows the level at a glance. [step] takes 1
 * or -1.
 *
 * **It has no slider.** The unit has thirteen positions, and each press goes one on. While the [level] is not
 * known, there is no next position, so neither button does anything.
 */
@Composable
internal fun LevelRow(label: String, level: Int?, refusal: String? = null, step: (Int) -> Unit) {
    ControlRow(label) {
        StepPill(
            label,
            level?.toString() ?: "—",
            canGoDown = level != null && level > 0,
            canGoUp = level != null && level < FULL,
            refusal,
            fraction = (level ?: 0) / FULL.toFloat(),
            step,
        )
    }
}

/** The level of a volume that is all the way up. */
private const val FULL = 100

/**
 * Minus, value and plus. Material has no control with this meaning, so the shape is the web page's and the buttons
 * are Material's. [fraction] is how full the bar under the value is, or none for no bar.
 */
@Composable
private fun StepPill(
    label: String,
    value: String,
    canGoDown: Boolean,
    canGoUp: Boolean,
    refusal: String?,
    fraction: Float? = null,
    step: (Int) -> Unit,
) {
    // The value is said again after each press, so nobody has to go and look for it.
    val said = Modifier.semantics { stateDescription = refusal ?: value }
    Surface(shape = CircleShape, color = palette.surface) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            RoundButton(
                "$label −", R.drawable.ic_minus, { step(-1) }, said, ButtonKind.Soft,
                enabled = refusal == null && canGoDown,
                circle = LargeCircle,
            )
            Column(
                // One width, so that the buttons of all the rows stand under each other.
                Modifier
                    .widthIn(min = 52.dp.withText())
                    .alpha(if (refusal == null) 1f else DISABLED)
                    .clearAndSetSemantics { contentDescription = "$label, $value" },
                horizontalAlignment = Alignment.CenterHorizontally,
            ) {
                Text(
                    value,
                    color = palette.text,
                    fontWeight = FontWeight.SemiBold,
                    style = MaterialTheme.typography.bodyLarge.copy(fontFeatureSettings = "tnum"),
                )
                if (fraction != null) LevelBar(fraction)
            }
            RoundButton(
                "$label +", R.drawable.ic_plus, { step(1) }, said, ButtonKind.Soft,
                enabled = refusal == null && canGoUp,
                circle = LargeCircle,
            )
        }
    }
}

@Composable
private fun LevelBar(fraction: Float) {
    Box(Modifier.size(44.dp.withText(), 4.dp).clip(CircleShape).background(palette.divider)) {
        Box(Modifier.fillMaxHeight().fillMaxWidth(fraction.coerceIn(0f, 1f)).background(palette.action))
    }
}

/** The unit does not say whether the melody is on, and can only turn it around. So this is a button, and no switch. */
@Composable
private fun MelodyRow(act: PlayerHandler, refusal: String?) {
    val scope = rememberCoroutineScope()
    val label = words("Melody")
    val turn = words("Toggle")
    ControlRow(label) {
        CkButton(
            turn,
            { scope.launch { act(PlayerAction.Melody) } },
            Modifier.semantics { contentDescription = "$label, $turn" }.refused(refusal),
            enabled = refusal == null,
        )
    }
}
