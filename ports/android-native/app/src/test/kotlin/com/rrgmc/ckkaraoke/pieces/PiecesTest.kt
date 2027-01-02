package com.rrgmc.ckkaraoke.pieces

import org.junit.Assert.assertEquals
import org.junit.Test

class PiecesTest {
    private val levels = listOf(0, 8, 16, 25, 33, 41, 50, 58, 66, 75, 83, 91, 100)

    @Test
    fun `a row says what it has and skips what it lacks`() {
        assertEquals("Rua Sem Fim, Banda Maré Alta, #2044", Song("Rua Sem Fim", "Banda Maré Alta", "#2044").spoken)
        assertEquals("Harbor, #12", Song("Harbor", artist = "", number = "#12").spoken)
        assertEquals("3, Harbor, Copper Lake, Ana", QueueEntry("Harbor", 3, "Copper Lake", by = "Ana").spoken)
    }

    @Test
    fun `the first song cannot go up and the last one cannot go down`() {
        fun steps(place: Int, isLast: Boolean) =
            QueueStep.entries.filter { QueueEntry("Harbor", place).can(it, isLast) }
        assertEquals(listOf(QueueStep.Down, QueueStep.Remove), steps(1, isLast = false))
        assertEquals(QueueStep.entries.toList(), steps(2, isLast = false))
        assertEquals(listOf(QueueStep.Up, QueueStep.Remove), steps(3, isLast = true))
        assertEquals(listOf(QueueStep.Remove), steps(1, isLast = true))
    }

    @Test
    fun `a level has the nearest place, and an unknown one the middle`() {
        assertEquals(0, placeOf(0, levels))
        assertEquals(9, placeOf(75, levels))
        assertEquals(8, placeOf(67, levels))
        assertEquals(12, placeOf(100, levels))
        assertEquals(6, placeOf(null, levels))
    }

    @Test
    fun `a step above zero has its sign`() =
        assertEquals(listOf("-2", "0", "+3"), listOf(-2, 0, 3).map(::signed))

    @Test
    fun `there is one entry for each letter and one for the digits`() {
        assertEquals(27, letters.size)
        assertEquals(FilterOption("A", "A"), letters.first())
        assertEquals(FilterOption("0", "0–9"), letters.last())
    }
}
