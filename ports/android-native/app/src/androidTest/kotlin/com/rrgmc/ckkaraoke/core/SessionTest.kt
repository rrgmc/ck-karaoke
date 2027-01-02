package com.rrgmc.ckkaraoke.core

import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import java.io.File
import java.util.UUID
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import kotlinx.coroutines.yield
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertTrue
import org.junit.Assert.fail
import org.junit.Test
import org.junit.runner.RunWith

/**
 * The whole way from Kotlin through the library and back, in the demo. No test searches the network: an address of
 * the phone itself where nothing answers takes the place of the search.
 */
@RunWith(AndroidJUnit4::class)
class SessionTest {
    private val context = InstrumentationRegistry.getInstrumentation().targetContext

    private fun withSession(languages: List<String> = listOf("en"), test: suspend (Session) -> Unit) = runBlocking {
        val folder = File(context.cacheDir, UUID.randomUUID().toString())
        val session = Session.open(
            thisDevice(context, Backend.UNIT, folder, address = "127.0.0.1:9").copy(languages = languages),
        )
        try {
            withTimeout(30_000) { test(session) }
        } finally {
            session.close()
            folder.deleteRecursively()
        }
    }

    private suspend fun expect(code: Code, step: suspend () -> Unit): SessionError {
        try {
            step()
        } catch (failure: SessionException) {
            assertEquals(code, failure.error.code)
            return failure.error
        }
        throw AssertionError("it did not fail")
    }

    @Test
    fun aSongIsQueuedInTheDemo() = withSession { session ->
        session.startDemo()
        // Updates of different kinds come in no fixed order.
        session.updates.first { it is Update.Connection && it.connection.online }

        val first = session.browse(BrowseRequest(mode = Mode.SONGS, limit = 5))
        assertEquals(5, first.songs.size)
        assertTrue("a list that Go never made is empty", first.folders.isEmpty())
        val next = session.browse(BrowseRequest(mode = Mode.SONGS, offset = first.nextOffset, limit = 5))
        assertNotEquals(first.songs.first(), next.songs.first())

        val id = first.songs.first().id.toString()
        assertFalse(session.songAction(SongAction.RESERVE, id).said.text.isEmpty())
        session.updates.first { update -> update is Update.Queue && update.queue.entries.any { it.songId == id } }
    }

    @Test
    fun anErrorHasACodeAndASentence() = withSession(listOf("pt-BR")) { session ->
        val error = expect(Code.NO_SONG_LIST) { session.browse(BrowseRequest(mode = Mode.SONGS)) }
        assertTrue(error.said.isNotEmpty())
        assertEquals("pt-BR", session.words().language)
        assertEquals("pt-BR", wordsFor(listOf("pt-PT")).language)
    }

    @Test
    fun closing() = withSession { session ->
        runBlocking {
            val loop = launch { session.updates.collect {} }
            yield()
            session.close()
            loop.join()
            session.close()
            session.suspend()
            assertEquals(WordTable(), session.words())
            expect(Code.CLOSED) { session.queue() }
        }
    }

    /** A collector that is canceled ends at once, and the next one is not ended with it. */
    @Test
    fun aCollectorCanBeCanceled() = withSession { session ->
        runBlocking {
            repeat(20) {
                val loop = launch { session.updates.collect {} }
                yield()
                loop.cancel()
                loop.join()
            }
            session.updates.first { it is Update.App }
        }
    }

    @Test
    fun manyCallsAtOnce() = withSession { session ->
        session.startDemo()
        runBlocking {
            List(100) { async { session.browse(BrowseRequest(mode = Mode.SONGS)).songs.size } }.awaitAll()
                .forEach { assertTrue(it > 0) }
        }
    }

    @Test
    fun theOptionsSayWhatGoCannotFind() {
        val options = thisDevice(context, Backend.QUEUE)
        assertTrue(options.sweep)
        assertTrue(options.timeZone.isNotEmpty())
        assertTrue(options.languages.isNotEmpty())
        if (options.networks.any { !it.matches(Regex("""[\d.]+/\d+""")) }) fail("${options.networks}")
    }
}
