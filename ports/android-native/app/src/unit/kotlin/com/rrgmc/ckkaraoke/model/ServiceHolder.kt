package com.rrgmc.ckkaraoke.model

import android.Manifest
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Build
import android.os.SystemClock
import android.util.Log
import androidx.activity.ComponentActivity
import androidx.activity.result.contract.ActivityResultContracts.RequestPermission
import com.rrgmc.ckkaraoke.CkApplication
import com.rrgmc.ckkaraoke.core.Backend
import kotlin.time.Duration
import kotlin.time.Duration.Companion.milliseconds
import kotlin.time.Duration.Companion.seconds
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

/** This flavor is CK Karaoke. */
internal val backend = Backend.UNIT

internal fun connectionHolder(app: CkApplication): ConnectionHolder = ServiceHolder(app)

/**
 * Keeps the session to the unit while the [ConnectionService] runs, which is for ten minutes after the app has left
 * the screen.
 *
 * **The service ends after the session, and never before.** From then on Android may freeze the process. A session
 * that is still open then keeps its place on the unit until the unit gives up on it.
 *
 * Everything here runs on the main thread, so a return to the app and an end cannot meet halfway.
 */
internal class ServiceHolder(private val app: CkApplication) : ConnectionHolder {
    private var isOnScreen = false

    /** Whether Android was asked for the service, and nobody has ended it since. */
    private var isHeld = false
    private var service: ConnectionService? = null
    private var ending: Job? = null

    override fun appears() {
        isOnScreen = true
        ending?.cancel()
        app.model.connect()
        if (isHeld) return
        try {
            app.startForegroundService(Intent(app, ConnectionService::class.java))
            isHeld = true
        } catch (refusal: IllegalStateException) {
            Log.w(TAG, "the service may not start", refusal)
            refused()
        }
    }

    override fun leaves() {
        isOnScreen = false
        // Not after Stop, which ends it at once.
        if (app.model.isConnecting.value) end(if (isHeld) app.start.hold else Duration.ZERO)
    }

    /** Closes the session now: for *Stop*, and for an app that was swiped away. */
    fun stop() = end(Duration.ZERO)

    private fun end(after: Duration) {
        ending?.cancel()
        ending = app.scope.launch {
            pause(after)
            app.model.disconnect()
            isHeld = false
            service?.finish()
            service = null
            Log.i(TAG, "the session is closed")
        }
    }

    /** A plain `delay` stands still while the phone sleeps. This one ends soon after it wakes up. */
    private suspend fun pause(time: Duration) {
        val end = SystemClock.elapsedRealtime().milliseconds + time
        while (true) {
            val left = end - SystemClock.elapsedRealtime().milliseconds
            if (left <= Duration.ZERO) return
            delay(minOf(left, 5.seconds))
        }
    }

    /** The service is there. It answers false when nothing needs it any more. */
    fun attach(started: ConnectionService): Boolean {
        if (isHeld) service = started
        return isHeld
    }

    /** The service is gone. When the session has not ended, Android took it. */
    fun lost(ended: ConnectionService) {
        if (ended === service) refused()
    }

    /** There is no service. The connection then lasts as long as the app is on the screen. */
    fun refused() {
        service = null
        isHeld = false
        if (!isOnScreen) stop()
    }

    /**
     * Asks for the notification, which needs a permission since Android 13. Without it the service runs all the same,
     * and its *Stop* is missing.
     */
    override fun prepare(window: ComponentActivity, isNew: Boolean) {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) return
        val permission = Manifest.permission.POST_NOTIFICATIONS
        // Registered for each window: the one that asked may be gone when the answer comes.
        val question = window.registerForActivityResult(RequestPermission()) { if (it) service?.show() }
        if (isNew && window.checkSelfPermission(permission) != PackageManager.PERMISSION_GRANTED) {
            question.launch(permission)
        }
    }

    companion object {
        const val TAG = "ckservice"
    }
}
