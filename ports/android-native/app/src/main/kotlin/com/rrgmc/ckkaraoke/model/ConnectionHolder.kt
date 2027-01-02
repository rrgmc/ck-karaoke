package com.rrgmc.ckkaraoke.model

import androidx.activity.ComponentActivity

/**
 * How long the app keeps its connection. Each flavor has its own, from its `connectionHolder`: a foreground service
 * in CK Karaoke, and the time on the screen in CK Queue Remote.
 *
 * Turning the phone is neither of the two: the window stays on the screen.
 */
internal interface ConnectionHolder {
    /** The app is on the screen, and needs the connection. */
    fun appears()

    /** The app has left the screen. */
    fun leaves()

    /** A window is made. [isNew] is false for one that only replaces another, such as after turning the phone. */
    fun prepare(window: ComponentActivity, isNew: Boolean) {}
}
