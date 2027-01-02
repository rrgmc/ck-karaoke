package com.rrgmc.ckkaraoke.words

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class WordsTest {
    private val words = Words(mapOf("Queue" to "Fila", "%d song" to "%d música", "%d songs" to "%d músicas"))

    @Test
    fun `a key with no translation is its own text`() {
        assertEquals("Fila", words("Queue"))
        assertEquals("Skip", words("Skip"))
        assertEquals("Queue", Words()("Queue"))
    }

    @Test
    fun `the values take the places of the verbs`() {
        assertEquals("Removed: Harbor", words("Removed: %s", "Harbor"))
        assertEquals("CK Karaoke 2.1.0 is out.", words("%s %s is out.", "CK Karaoke", "2.1.0"))
        // A title with a `%` or a `$` is no pattern.
        assertEquals("Removed: 100% \$1 %s", words("Removed: %s", "100% \$1 %s"))
    }

    @Test
    fun `a translation may turn the values around`() {
        val turned = Words(mapOf("%d read from %d" to "%[2]d de %[1]d, %d%%"))
        assertEquals("7 de 3, 7%", turned("%d read from %d", 3, 7))
    }

    @Test
    fun `a text with no values keeps its percent sign`() = assertEquals("50%", words("50%"))

    @Test
    fun `a verb with no value stays`() = assertEquals("a %s", words("%s %s", "a"))

    @Test
    fun `one is the singular and everything else the plural`() {
        fun songs(count: Int) = words.count(count, "%d song", "%d songs")
        assertEquals(listOf("0 músicas", "1 música", "2 músicas"), listOf(songs(0), songs(1), songs(2)))
    }

    @Test
    fun `i18n has every key that the app asks for`() {
        val keys = keysIn("src/main/kotlin")
        assertTrue("the keys are found", keys.size > 20)
        assertEquals(emptyList<Any>(), keys.filterNot { (key, _) -> key in portugueseInGo })
    }
}
