package com.rrgmc.ckkaraoke.pieces

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.test.SemanticsMatcher
import androidx.compose.ui.test.assert
import androidx.compose.ui.test.assertIsEnabled
import androidx.compose.ui.test.assertIsNotEnabled
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithContentDescription
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performScrollTo
import com.rrgmc.ckkaraoke.theme.CkTheme
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test

/** The volumes go by steps, as far as they can. */
class MixerTest {
    @get:Rule
    val compose = createComposeRule()

    private val sent = mutableListOf<PlayerAction>()

    private fun show(mixer: Mixer, refusal: String? = null) = compose.setContent {
        CkTheme {
            Column(Modifier.verticalScroll(rememberScrollState())) { MixerRows(mixer, { sent += it }, refusal) }
        }
    }

    private fun button(name: String) = compose.onNodeWithContentDescription(name)

    private fun says(state: String) = SemanticsMatcher.expectValue(SemanticsProperties.StateDescription, state)

    @Test
    fun eachPressIsOneStep() {
        show(Mixer(key = 0, tempo = 0, song = 75, mic = 50, echo = 8, steps = -6..6))
        for (name in listOf("Song +", "Song −", "Mic +", "Echo −")) button(name).performScrollTo().performClick()
        compose.waitForIdle()
        assertEquals(
            listOf(PlayerAction.Song(1), PlayerAction.Song(-1), PlayerAction.Mic(1), PlayerAction.Echo(-1)), sent,
        )
        button("Song +").assert(says("75"))
        button("Song, 75").assertExists()
    }

    @Test
    fun aLevelStopsAtItsEnds() {
        show(Mixer(key = 0, tempo = 0, song = 100, mic = 0, echo = null, steps = -6..6))
        button("Song +").assertIsNotEnabled()
        button("Song −").assertIsEnabled()
        button("Mic +").assertIsEnabled()
        button("Mic −").assertIsNotEnabled()
        // Nobody knows where the next step from an unknown level goes.
        button("Echo +").assertIsNotEnabled().assert(says("—"))
        button("Echo −").assertIsNotEnabled()
    }

    @Test
    fun aRefusalIsSaid() {
        show(Mixer(key = 0, tempo = 0, song = 50, mic = 50, echo = 50, steps = -6..6), refusal = "The unit is away.")
        button("Mic +").assertIsNotEnabled().assert(says("The unit is away."))
    }
}
