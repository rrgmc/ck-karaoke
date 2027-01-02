package com.rrgmc.ckkaraoke.pieces

import androidx.compose.foundation.layout.Box
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.platform.WindowInfo
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.junit4.v2.createComposeRule
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.unit.DpSize
import androidx.compose.ui.unit.dp
import com.rrgmc.ckkaraoke.gallery.LiveNowCard
import com.rrgmc.ckkaraoke.theme.CkTheme
import org.junit.Rule
import org.junit.Test

/** The player fits in a [Sheet], from the bottom of a phone and beside a control of a tablet. */
class SheetTest {
    @get:Rule
    val compose = createComposeRule()

    private fun show(window: DpSize) {
        val info = object : WindowInfo {
            override val isWindowFocused = true
            override val containerDpSize = window
        }
        compose.setContent {
            CompositionLocalProvider(LocalWindowInfo provides info) {
                CkTheme { Box { Sheet("Now Playing", {}) { LiveNowCard() } } }
            }
        }
        compose.onNodeWithText("Pause").assertIsDisplayed()
    }

    @Test
    fun holdsThePlayerOnAPhone() = show(DpSize(400.dp, 800.dp))

    @Test
    fun holdsThePlayerOnATablet() = show(DpSize(1280.dp, 800.dp))
}
