package com.rrgmc.ckkaraoke.model

import com.rrgmc.ckkaraoke.CkApplication
import com.rrgmc.ckkaraoke.core.Backend
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch

/** This flavor is CK Queue Remote. */
internal val backend = Backend.QUEUE

internal fun connectionHolder(app: CkApplication): ConnectionHolder = ScreenHolder(app)

/**
 * Asks the queue manager while the app is on the screen, and no longer. It speaks HTTP, so nobody has to be told
 * that the phone is gone.
 */
private class ScreenHolder(private val app: CkApplication) : ConnectionHolder {
    private var ending: Job? = null

    override fun appears() {
        ending?.cancel()
        app.model.connect()
    }

    override fun leaves() {
        ending = app.scope.launch { app.model.disconnect() }
    }
}
