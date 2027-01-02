package com.rrgmc.ckkaraoke.lists

import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.cancelChildren
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.yield
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

/** A list of songs, and the place in it that a screen returns to. */
class RowListTest {
    private class Asked(val filter: String, val offset: Int, val count: Int)

    /** Holds each question until the test answers it. */
    private class Desk {
        val asked = mutableListOf<Asked>()
        private val waiting = ArrayDeque<CompletableDeferred<RowsPage<String>>>()

        suspend fun read(filter: String, offset: Int, count: Int): RowsPage<String> {
            asked += Asked(filter, offset, count)
            return CompletableDeferred<RowsPage<String>>().also(waiting::add).await()
        }

        suspend fun answer(vararg rows: String, more: Boolean = false) = answer(rows.toList(), more)

        suspend fun answer(rows: List<String>, more: Boolean = false) {
            waiting.removeFirst().complete(RowsPage(rows, more))
            settle()
        }

        suspend fun fail() {
            waiting.removeFirst().completeExceptionally(IllegalStateException("Broken."))
            settle()
        }

        suspend fun questions(count: Int) {
            settle()
            assertEquals(count, asked.size)
        }

        /** Everything that can run now has run. */
        private suspend fun settle() = repeat(10) { yield() }
    }

    private val desk = Desk()

    private fun CoroutineScope.list() = RowList("", this, { it.message.orEmpty() }, desk::read)

    private fun test(steps: suspend CoroutineScope.(RowList<String, String>) -> Unit) =
        runBlocking {
            steps(list())
            // A question that a test leaves open would hold it forever.
            coroutineContext.cancelChildren()
        }

    @Test
    fun `an older answer never replaces a newer one`() = test { list ->
        list.narrow { "l" }
        desk.questions(1)
        list.narrow { "la" }
        list.narrow { "lan" }
        desk.questions(1)
        desk.answer("Lighthouse")
        desk.questions(2)
        assertTrue("the answer to an old question is dropped", list.rows.isEmpty())
        assertEquals("and what was typed in between is never asked", "lan", desk.asked[1].filter)
        desk.answer("Paper Lanterns")
        assertEquals(listOf("Paper Lanterns"), list.rows)
    }

    @Test
    fun `the rows stay until the answer comes`() = test { list ->
        list.start()
        desk.questions(1)
        desk.answer("One", "Two")
        list.narrow { "x" }
        desk.questions(2)
        assertEquals(2, list.rows.size)
        desk.answer()
        assertEquals(0, list.rows.size)
    }

    @Test
    fun `the next page is added once`() = test { list ->
        list.start()
        desk.questions(1)
        desk.answer("One", "Two", more = true)
        list.more()
        list.more()
        desk.questions(2)
        assertEquals(2, desk.asked[1].offset)
        desk.answer("Three")
        assertEquals(listOf("One", "Two", "Three"), list.rows)
        list.more()
        desk.questions(2)
    }

    @Test
    fun `a page of an old list is dropped`() = test { list ->
        list.start()
        desk.questions(1)
        desk.answer("One", more = true)
        list.more()
        desk.questions(2)
        list.narrow { "samba" }
        desk.questions(3)
        desk.answer("Two")
        desk.answer("Rua Sem Fim")
        assertEquals(listOf("Rua Sem Fim"), list.rows)
    }

    @Test
    fun `a failure keeps the rows and says why`() = test { list ->
        list.start()
        desk.questions(1)
        desk.answer("One", more = true)
        list.more()
        desk.questions(2)
        desk.fail()
        assertEquals(listOf("One"), list.rows)
        assertEquals("Broken.", list.failure)
        list.more()
        desk.questions(3)
        desk.answer("Two")
        assertNull(list.failure)
        assertEquals(listOf("One", "Two"), list.rows)
    }

    @Test
    fun `reading again asks for the rows that are there`() = test { list ->
        list.start()
        desk.questions(1)
        desk.answer(List(100) { "Song $it" }, more = true)
        list.again()
        desk.questions(2)
        assertEquals(0, desk.asked[1].offset)
        assertEquals(100, desk.asked[1].count)
    }

    @Test
    fun `it goes back to the place where somebody was`() = test { list ->
        list.restore("samba", ListPlace(80, 12))
        desk.questions(1)
        assertEquals("samba", desk.asked[0].filter)
        assertEquals("with a page after that row", 80 + RowList.PAGE, desk.asked[0].count)
        desk.answer(List(140) { "Song $it" })
        assertEquals(ListPlace(80, 12), list.place)
    }

    @Test
    fun `a place that is gone is the top`() = test { list ->
        list.restore("samba", ListPlace(80, 12))
        desk.questions(1)
        desk.answer("One")
        assertEquals(ListPlace(0, 0), list.place)
    }

    @Test
    fun `a new filter starts at the top`() = test { list ->
        list.restore("", ListPlace(30, 0))
        desk.questions(1)
        desk.answer(List(90) { "Song $it" })
        list.narrow { "x" }
        assertEquals(ListPlace(0, 0), list.place)
        desk.questions(2)
        desk.answer("One")
    }
}
