package com.rrgmc.ckkaraoke.pieces

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Slider
import androidx.compose.material3.SliderDefaults
import androidx.compose.material3.SliderState
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import com.rrgmc.ckkaraoke.R
import com.rrgmc.ckkaraoke.theme.palette
import com.rrgmc.ckkaraoke.words.words
import kotlin.math.abs
import kotlin.math.roundToInt
import kotlinx.coroutines.launch

/** The key, the tempo, the three levels and the guide melody, each on a line of its own. */
@Composable
internal fun MixerRows(mixer: Mixer, act: PlayerHandler, refusal: String?) {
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
    LevelRow(words("Song"), mixer.song, mixer.levels, { act(PlayerAction.Song(it)) }, refusal = refusal)
    LevelRow(words("Mic"), mixer.mic, mixer.levels, { act(PlayerAction.Mic(it)) }, refusal = refusal)
    LevelRow(words("Echo"), mixer.echo, mixer.levels, { act(PlayerAction.Echo(it)) }, refusal = refusal)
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

/**
 * Minus, value and plus in one pill, with the way back to zero beside it while there is one. Material has no control
 * with this meaning, so the shape is the web page's and the buttons are Material's.
 */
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
    fun send(action: PlayerAction): () -> Unit = { scope.launch { act(action) } }
    ControlRow(label) {
        FlowRow(
            horizontalArrangement = Arrangement.spacedBy(8.dp, Alignment.End),
            itemVerticalAlignment = Alignment.CenterVertically,
        ) {
            val back = words("reset")
            // It keeps its place at zero, or the label would move with the first step.
            CkButton(
                back,
                send(reset),
                Modifier.semantics { contentDescription = "$label, $back" }.refused(refusal),
                ButtonKind.Plain,
                enabled = refusal == null && value != 0,
                contentPadding = TightPadding,
            )
            // The value is said again after each press, so nobody has to go and look for it.
            val said = Modifier.semantics { stateDescription = refusal ?: signed(value) }
            Surface(shape = CircleShape, color = palette.surface) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    RoundButton(
                        "$label −", R.drawable.ic_minus, send(step(-1)), said, ButtonKind.Soft,
                        enabled = refusal == null && value > steps.first,
                        circle = LargeCircle,
                    )
                    Text(
                        signed(value),
                        Modifier
                            .widthIn(min = 44.dp)
                            .clearAndSetSemantics { contentDescription = "$label, ${signed(value)}" },
                        color = if (refusal == null) palette.text else palette.text.copy(alpha = DISABLED),
                        fontWeight = FontWeight.SemiBold,
                        textAlign = TextAlign.Center,
                        style = MaterialTheme.typography.bodyLarge.copy(fontFeatureSettings = "tnum"),
                    )
                    RoundButton(
                        "$label +", R.drawable.ic_plus, send(step(1)), said, ButtonKind.Soft,
                        enabled = refusal == null && value < steps.last,
                        circle = LargeCircle,
                    )
                }
            }
        }
    }
}

private const val DISABLED_TRACK = 0.12f

/** The place in [levels] nearest to [level]. An unknown level is in the middle, so a first touch is no extreme. */
internal fun placeOf(level: Int?, levels: List<Int>): Int =
    if (level == null) levels.size / 2 else levels.indices.minBy { abs(levels[it] - level) }

/**
 * A level that the unit knows in a few [levels]. [set] returns when the unit has answered.
 *
 * It says the level of the finger while somebody moves it, and sends one when the finger leaves it.
 */
@Composable
fun LevelRow(
    label: String,
    level: Int?,
    levels: List<Int>,
    set: suspend (Int) -> Unit,
    modifier: Modifier = Modifier,
    refusal: String? = null,
) {
    // Where the finger has it. The unit's own updates must not pull the slider from under it.
    var draft by remember { mutableStateOf<Float?>(null) }
    var isDragging by remember { mutableStateOf(false) }
    // Counts the levels sent, so that only the answer to the last one gives the slider back.
    var sent by remember { mutableIntStateOf(0) }
    val scope = rememberCoroutineScope()
    val last = levels.lastIndex
    val isKnown = level != null || draft != null
    val shown = (draft?.let { levels[it.roundToInt().coerceIn(0, last)] } ?: level)?.toString() ?: "—"
    val place = remember(last) { SliderState(steps = last - 1, trackRange = 0f..last.toFloat()) }
    place.value = draft ?: placeOf(level, levels).toFloat()

    Column(modifier) {
        RowLine()
        Row(
            Modifier.fillMaxWidth().padding(vertical = 4.dp),
            horizontalArrangement = Arrangement.spacedBy(12.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            // One width, so that the three sliders stand under each other.
            ControlLabel(label, Modifier.width(80.dp.withText()).clearAndSetSemantics {})
            Slider(
                place,
                onValueChange = {
                    draft = it
                    isDragging = true
                },
                Modifier.weight(1f).semantics {
                    contentDescription = label
                    stateDescription = refusal ?: shown
                },
                enabled = refusal == null,
                onValueChangeFinished = {
                    isDragging = false
                    draft?.let { finger ->
                        sent += 1
                        val mine = sent
                        scope.launch {
                            set(levels[finger.roundToInt().coerceIn(0, last)])
                            // Not while a later drag goes on, or waits for its own answer.
                            if (!isDragging && mine == sent) draft = null
                        }
                    }
                },
                colors = SliderDefaults.colors(
                    // An unknown level has no filled part, which would look like one.
                    thumbColor = if (isKnown) palette.action else palette.textDim,
                    activeTrackColor = if (isKnown) palette.action else palette.divider,
                    inactiveTrackColor = palette.divider,
                    // Material draws a dot at each step, which is no help with this many.
                    activeTickColor = Color.Transparent,
                    inactiveTickColor = Color.Transparent,
                    disabledActiveTickColor = Color.Transparent,
                    disabledInactiveTickColor = Color.Transparent,
                    disabledActiveTrackColor =
                        palette.text.copy(alpha = if (isKnown) DISABLED else DISABLED_TRACK),
                    disabledInactiveTrackColor = palette.text.copy(alpha = DISABLED_TRACK),
                ),
            )
            Text(
                shown,
                Modifier.widthIn(min = 32.dp.withText()).clearAndSetSemantics {},
                color = if (refusal == null) palette.text else palette.text.copy(alpha = DISABLED),
                fontWeight = FontWeight.SemiBold,
                textAlign = TextAlign.End,
                style = MaterialTheme.typography.bodyLarge.copy(fontFeatureSettings = "tnum"),
            )
        }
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
