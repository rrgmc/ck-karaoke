package com.rrgmc.ckkaraoke.theme

import androidx.compose.ui.graphics.toArgb
import java.io.File
import org.junit.Assert.assertTrue
import org.junit.Test

class PaletteTest {
    /** Android draws the first ground from a resource, and Compose every later one from the palette. */
    @Test
    fun `the first frame has the color of the screen`() {
        for ((folder, palette) in listOf("values" to LightPalette, "values-night" to DarkPalette)) {
            val screen = "#%08X".format(palette.screen.toArgb())
            val file = File("src/main/res/$folder/palette.xml").readText()
            assertTrue(folder, """<color name="screen">$screen</color>""" in file)
        }
    }
}
