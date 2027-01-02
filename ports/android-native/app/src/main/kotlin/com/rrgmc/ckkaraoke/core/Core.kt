package com.rrgmc.ckkaraoke.core

import com.sun.jna.Library
import com.sun.jna.Native
import com.sun.jna.Pointer
import kotlinx.coroutines.CoroutineDispatcher
import kotlinx.coroutines.Dispatchers
import org.json.JSONArray
import org.json.JSONObject

/** The C functions of `ports/native/include/ckcore.h`. JNA finds them by these names, so R8 must keep them. */
@Suppress("FunctionName")
internal interface CkCore : Library {
    fun CKOpen(options: String): Pointer?

    fun CKCall(session: Long, step: String, values: String): Pointer?

    fun CKNext(session: Long): Pointer?

    fun CKClose(session: Long): Pointer?

    fun CKFree(answer: Pointer)
}

internal val core: CkCore by lazy {
    Native.load("ckcore", CkCore::class.java, mapOf(Library.OPTION_STRING_ENCODING to "UTF-8"))
}

/**
 * Where the calls wait. It is apart from the other uses of `Dispatchers.IO`, so neither keeps the other one from a
 * thread.
 */
internal val calls: CoroutineDispatcher = Dispatchers.IO.limitedParallelism(64, "ckcore-calls")

internal fun callCore(session: Long, step: String, values: JSONObject): Any? =
    answer(core.CKCall(session, step, values.toString()))

/** Calls a step without a session, which never waits. */
internal fun callFree(step: String, values: JSONObject): Any? = callCore(0, step, values)

/** Reads an answer and gives its memory back. */
internal fun answer(pointer: Pointer?): Any? {
    checkNotNull(pointer) { "the core gave no answer" }
    val json = try {
        JSONObject(pointer.getString(0, "UTF-8"))
    } finally {
        core.CKFree(pointer)
    }
    json.optJSONObject("error")?.let { throw SessionException(SessionError(it)) }
    return json.opt("value")
}

/** A list. Go writes null for one that was never made. */
internal fun <Item> JSONObject.list(name: String, item: JSONArray.(Int) -> Item): List<Item> {
    val array = optJSONArray(name) ?: return emptyList()
    return List(array.length()) { array.item(it) }
}

/** A table from text to text. */
internal fun JSONObject.texts(name: String): Map<String, String> {
    val table = optJSONObject(name) ?: return emptyMap()
    return buildMap(table.length()) { for (key in table.keys()) put(key, table.getString(key)) }
}
