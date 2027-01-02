package com.rrgmc.ckkaraoke.core

import android.content.Context
import android.net.ConnectivityManager
import android.net.LinkProperties
import android.os.Build
import android.os.LocaleList
import java.io.File
import java.net.Inet4Address
import java.util.TimeZone

/** What the app talks to. It is fixed when an app is built. */
enum class Backend(val raw: String) {
    /** A karaoke unit. */
    UNIT("unit"),

    /** A queue manager. */
    QUEUE("queue"),
}

/** The app's data folder. It is the one of the web-based app with the same ID, so an update finds what is in it. */
fun dataFolder(context: Context): File = context.filesDir.resolve("data")

/**
 * The options for this phone, with its languages, its time zone and its network. [address] is where the machine is,
 * and empty to search the network for it.
 */
fun thisDevice(
    context: Context,
    backend: Backend,
    folder: File = dataFolder(context),
    address: String = "",
): SessionOptions {
    val link = activeLink(context)
    val zone = TimeZone.getDefault()
    val languages = LocaleList.getDefault()
    return SessionOptions(
        backend = backend.raw,
        dir = folder.path,
        languages = List(languages.size()) { languages[it].toLanguageTag() },
        name = Build.MODEL,
        address = address,
        // Android keeps an answer to a question for the whole network from the queue app, and the list of the
        // phone's networks from Go.
        sweep = backend == Backend.QUEUE,
        networks = link?.linkAddresses.orEmpty()
            .filter { it.address is Inet4Address }
            .map { "${it.address.hostAddress}/${it.prefixLength}" },
        // A link-local server needs the name of an interface, which Go may not look up.
        dns = link?.dnsServers.orEmpty().filter { !it.isLinkLocalAddress }.mapNotNull { it.hostAddress },
        timeZone = zone.id,
        timeZoneOffset = zone.getOffset(System.currentTimeMillis()) / 1000,
    )
}

private fun activeLink(context: Context): LinkProperties? {
    val manager = context.getSystemService(ConnectivityManager::class.java) ?: return null
    return manager.activeNetwork?.let(manager::getLinkProperties)
}
