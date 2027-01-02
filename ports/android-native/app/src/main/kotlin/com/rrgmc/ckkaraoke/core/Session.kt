package com.rrgmc.ckkaraoke.core

import kotlin.coroutines.resume
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.suspendCancellableCoroutine
import kotlinx.coroutines.withContext
import org.json.JSONObject

/**
 * The app without its screen: the machine, the songs, the favorites and the queue, in Go.
 *
 * Its methods are in [SessionSteps], one for each step. All of them may be called from any thread. A `suspend` one
 * waits on a thread that is not the caller's. One that fails throws a [SessionException].
 *
 * ```kotlin
 * val session = Session.open(thisDevice(context, Backend.UNIT))
 * val page = session.browse(BrowseRequest(mode = Mode.SONGS, text = "moon"))
 * session.updates.collect { update ->
 *     if (update is Update.Queue) show(update.queue)
 * }
 * ```
 *
 * **Keep the session as long as the process needs it, and [close] it.** Only then does the machine know that this
 * phone is gone. Two sessions never share a data folder.
 */
class Session private constructor(private val number: Long) : SessionSteps() {
    /** One wait at a time. */
    private val waits = Dispatchers.IO.limitedParallelism(1, "ckcore-updates")

    /**
     * What changed, until the session closes. **Each collector first gets everything as it is now**, in no fixed
     * order. A slow one skips to the newest of each kind and misses nothing that still holds.
     *
     * Have one collector at a time, such as the app's model: two would share the updates between them.
     */
    val updates: Flow<Update> = flow {
        tellAll()
        while (true) emit(next() ?: break)
    }

    /**
     * Closes the connection to the machine and everything else, and returns when that is done. It ends the calls
     * that still run. A later call fails with [Code.CLOSED].
     */
    suspend fun close() {
        withContext(NonCancellable + calls) { answer(core.CKClose(number)) }
    }

    override suspend fun call(step: String, values: JSONObject): Any? =
        withContext(calls) { callCore(number, step, values) }

    override fun callNow(step: String, values: JSONObject): Any? =
        try {
            callCore(number, step, values)
        } catch (_: SessionException) {
            null
        }

    /** The next update, or null when the session is closed. */
    private suspend fun next(): Update? {
        while (true) {
            val next = suspendCancellableCoroutine { waiting ->
                waiting.invokeOnCancellation { callNow("stopWaiting", JSONObject()) }
                waits.dispatch(waiting.context) {
                    waiting.resume(runCatching { Update.of(answer(core.CKNext(number)) as JSONObject) })
                }
            }
            val failure = next.exceptionOrNull() ?: return next.getOrNull()
            // The end of the collector before this one can arrive late. This one goes on then.
            when ((failure as? SessionException)?.error?.code) {
                Code.CANCELED -> continue
                Code.CLOSED -> return null
                else -> throw failure
            }
        }
    }

    companion object {
        /**
         * Opens the data folder and starts to look for the machine. It returns before anything is found: [updates]
         * says what happens.
         */
        suspend fun open(options: SessionOptions): Session =
            // Not canceled halfway, or nobody could close it.
            withContext(NonCancellable + calls) {
                Session((answer(core.CKOpen(options.toJson().toString())) as JSONObject).getLong("session"))
            }
    }
}

/** What a step answers in place of a result. */
class SessionException(val error: SessionError) : Exception(error.said)
