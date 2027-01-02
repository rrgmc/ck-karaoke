package com.rrgmc.ckkaraoke.words

import java.io.File

private const val TEXT = """"((?:[^"\\]|\\.)*)""""

/** The Portuguese table of the Go package, as its source has it. */
val portugueseInGo: Map<String, String> by lazy {
    Regex("$TEXT:\\s*$TEXT").findAll(File("../../../i18n/pt_br.go").readText())
        .associate { (it.groupValues[1]) to it.groupValues[2] }
}

/** Every key that the sources in [folder] write out, with the file. */
fun keysIn(folder: String): List<Pair<String, String>> {
    val one = Regex("""\bwords\(\s*$TEXT""")
    val two = Regex("""\bwords\.count\([^"]*$TEXT,\s*$TEXT""")
    return File(folder).walk().filter { it.extension == "kt" }.flatMap { file ->
        val text = file.readText()
        (one.findAll(text) + two.findAll(text)).flatMap { it.groupValues.drop(1) }.map { it to file.name }
    }.toList()
}
