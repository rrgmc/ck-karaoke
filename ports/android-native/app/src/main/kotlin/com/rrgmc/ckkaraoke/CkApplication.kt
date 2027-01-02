package com.rrgmc.ckkaraoke

import android.app.Application
import com.rrgmc.ckkaraoke.core.dataFolder
import com.rrgmc.ckkaraoke.core.thisDevice
import com.rrgmc.ckkaraoke.model.AppModel
import com.rrgmc.ckkaraoke.model.ConnectionHolder
import com.rrgmc.ckkaraoke.model.Start
import com.rrgmc.ckkaraoke.model.backend
import com.rrgmc.ckkaraoke.model.connectionHolder
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.MainScope
import kotlinx.coroutines.launch

/** Holds what lives as long as the process: the model, and what keeps its connection. */
class CkApplication : Application() {
    /** It never ends. Android ends the process. */
    internal val scope: CoroutineScope = MainScope()

    val model = AppModel(scope) {
        thisDevice(
            this,
            backend,
            if (start.folder.isEmpty()) dataFolder(this) else cacheDir.resolve(start.folder),
            start.address,
        )
    }

    internal var start = Start()
        private set

    internal val holder: ConnectionHolder by lazy { connectionHolder(this) }

    /** The window on the screen, or null. */
    private var shown: MainActivity? = null

    /** Connects again after *Stop* in the notification, for a button on the screen. */
    fun connect() = holder.appears()

    internal fun startAs(start: Start) {
        this.start = start
    }

    internal fun appears(window: MainActivity) {
        val isReplacing = shown != null
        shown = window
        // After Stop in the notification, turning the phone is no return to the app.
        if (isReplacing && !model.isConnecting.value) return
        holder.appears()
        // Not in the holder: nothing but a debug build asks for it.
        if (start.isDemo && !isReplacing) scope.launch { model.run { startDemo() } }
    }

    /** One window can take the place of another before the first one is told to go. */
    internal fun leaves(window: MainActivity) {
        if (shown !== window) return
        shown = null
        holder.leaves()
    }
}
