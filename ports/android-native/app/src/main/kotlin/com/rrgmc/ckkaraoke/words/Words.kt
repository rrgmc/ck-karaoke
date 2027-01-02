package com.rrgmc.ckkaraoke.words

import androidx.compose.runtime.Composable
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.runtime.staticCompositionLocalOf

/**
 * The words of the app in one language, from the package `i18n` of this repository.
 *
 * **The key is the English text**, as in Go, so English needs no [table]. A key that the table lacks gives the
 * English text. `words("Queue")` is one, and `words("Queued: %s", title)` has a value in it.
 *
 * **Write the key out, right after the bracket.** A test finds it there, and checks that `i18n` has it.
 */
@Immutable
class Words(private val table: Map<String, String> = emptyMap()) {
    /** With no [values] the text is returned as it is, so it may hold a `%` of its own. */
    operator fun invoke(key: String, vararg values: Any): String {
        val text = table[key] ?: key
        return if (values.isEmpty()) text else text.filled(values)
    }

    /**
     * The singular or the plural, each a key of its own. [count] is the first value, before the [values]. Every
     * language of the app has the singular for exactly one.
     */
    fun count(count: Int, one: String, other: String, vararg values: Any): String =
        invoke(if (count == 1) one else other, count, *values)
}

private val verb = Regex("""%(?:\[(\d+)])?([sd%])""")

/** Puts the [values] in the place of Go's `%s`, `%d` and `%[2]s`. After `%[2]s`, `%s` is the third. */
private fun String.filled(values: Array<out Any>): String {
    var next = 0
    return verb.replace(this) { found ->
        val (place, kind) = found.destructured
        if (kind == "%") return@replace "%"
        if (place.isNotEmpty()) next = place.toInt() - 1
        // A verb with no value stays visible, and does not end the app.
        values.getOrNull(next++)?.toString() ?: found.value
    }
}

val LocalWords = staticCompositionLocalOf { Words() }

/** The words in the language that is on. */
val words: Words
    @Composable @ReadOnlyComposable get() = LocalWords.current
