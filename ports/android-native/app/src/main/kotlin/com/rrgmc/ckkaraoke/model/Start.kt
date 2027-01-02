package com.rrgmc.ckkaraoke.model

import android.content.Context
import android.content.Intent
import android.content.pm.ApplicationInfo
import kotlin.time.Duration
import kotlin.time.Duration.Companion.minutes
import kotlin.time.Duration.Companion.seconds

/**
 * How the app starts. **Only a debug build takes another one than the default**, from the extras of the intent, for
 * the tests and for a developer:
 *
 *     adb shell am start -n <app>/com.rrgmc.ckkaraoke.MainActivity --es address 127.0.0.1:9 --ez demo true
 *
 * Without an address the app searches the network.
 */
internal data class Start(
    /** `address`: where the machine is. */
    val address: String = "",
    /** `folder`: the name of a data folder among the files that Android may delete, in place of the app's own. */
    val folder: String = "",
    /** `demo`: opens the demo. */
    val isDemo: Boolean = false,
    /** `hold`, in seconds: how long the connection stays after the app has left the screen. */
    val hold: Duration = 10.minutes,
) {
    companion object {
        /** What the [intent] asks for, or null when it asks for nothing or may not. */
        fun of(intent: Intent, context: Context): Start? {
            val isDebug = context.applicationInfo.flags and ApplicationInfo.FLAG_DEBUGGABLE != 0
            val address = intent.getStringExtra("address")
            if (!isDebug || address == null) return null
            val hold = intent.getIntExtra("hold", 0)
            return Start(
                address,
                intent.getStringExtra("folder").orEmpty(),
                intent.getBooleanExtra("demo", false),
                if (hold > 0) hold.seconds else 10.minutes,
            )
        }
    }
}
