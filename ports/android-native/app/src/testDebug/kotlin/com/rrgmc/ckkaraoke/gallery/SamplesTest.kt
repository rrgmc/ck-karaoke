package com.rrgmc.ckkaraoke.gallery

import com.rrgmc.ckkaraoke.words.keysIn
import com.rrgmc.ckkaraoke.words.portugueseInGo
import org.junit.Assert.assertEquals
import org.junit.Test

class SamplesTest {
    /** A key that the samples lack is shown in English, and a page in two languages hides a mistake. */
    @Test
    fun `the gallery has the Portuguese words of i18n`() {
        val keys = (keysIn("src/main/kotlin/com/rrgmc/ckkaraoke/pieces") + keysIn("src/debug/kotlin")).map { it.first }.distinct()
        assertEquals(keys.associateWith { portugueseInGo[it] }, keys.associateWith { Samples.portuguese(it) })
    }
}
