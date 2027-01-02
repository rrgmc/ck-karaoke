package com.rrgmc.ckkaraoke.gallery

import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.hasScrollAction
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.v2.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performScrollTo
import org.junit.Rule
import org.junit.Test

/** The gallery opens, and leads to each page and back. */
class GalleryTest {
    @get:Rule
    val compose = createAndroidComposeRule<GalleryActivity>()

    @Test
    fun opensEveryPage() {
        for (page in GalleryPage.entries - GalleryPage.Screen) {
            compose.onNodeWithText(page.name).performScrollTo().performClick()
            compose.onNodeWithText("Gallery").assertDoesNotExist()
            back()
        }
        compose.onNodeWithText(GalleryPage.Screen.name).performScrollTo().performClick()
        compose.onNodeWithText("208 songs").assertIsDisplayed()
        back()
    }

    private fun back() {
        compose.runOnUiThread { compose.activity.onBackPressedDispatcher.onBackPressed() }
        compose.onNodeWithText("Gallery").assertIsDisplayed()
    }
}
