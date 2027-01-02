package com.rrgmc.ckkaraoke.gallery

import androidx.compose.ui.test.ExperimentalTestApi
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.hasText
import androidx.compose.ui.test.junit4.v2.createAndroidComposeRule
import androidx.compose.ui.test.onNodeWithText
import androidx.compose.ui.test.performClick
import androidx.compose.ui.test.performScrollTo
import androidx.compose.ui.test.waitUntilAtLeastOneExists
import org.junit.Rule
import org.junit.Test

/** The gallery opens, and leads to each page and back. */
@OptIn(ExperimentalTestApi::class)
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
        // The list reads its songs after the page has opened.
        compose.waitUntilAtLeastOneExists(hasText("208 songs"), timeoutMillis = 5_000)
        back()
    }

    private fun back() {
        compose.runOnUiThread { compose.activity.onBackPressedDispatcher.onBackPressed() }
        compose.onNodeWithText("Gallery").assertIsDisplayed()
    }
}
