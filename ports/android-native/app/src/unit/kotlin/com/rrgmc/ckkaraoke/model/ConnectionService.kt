package com.rrgmc.ckkaraoke.model

import android.app.ForegroundServiceStartNotAllowedException
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Intent
import android.content.pm.ServiceInfo
import android.graphics.drawable.Icon
import android.os.Build
import android.os.IBinder
import android.util.Log
import androidx.compose.ui.graphics.toArgb
import com.rrgmc.ckkaraoke.CkApplication
import com.rrgmc.ckkaraoke.MainActivity
import com.rrgmc.ckkaraoke.R
import com.rrgmc.ckkaraoke.theme.LightPalette
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.launch

/**
 * Keeps Android from freezing the app while its session to the unit is open, and says so in a notification with
 * *Stop*. The [ServiceHolder] decides when it starts and when it ends.
 */
internal class ConnectionService : Service() {
    private val app get() = application as CkApplication
    private val holder get() = app.holder as ServiceHolder
    private var showing: Job? = null

    override fun onCreate() {
        super.onCreate()
        val isAllowed = show()
        if (!isAllowed) holder.refused()
        if (!isAllowed || !holder.attach(this)) {
            stopSelf()
            return
        }
        showing = app.scope.launch {
            app.model.connection.map { it?.online == true }.distinctUntilChanged().collect { show() }
        }
    }

    /** Goes to the foreground, or changes the notification there. It answers false when Android does not allow it. */
    fun show(): Boolean {
        try {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                startForeground(ID, notification(), ServiceInfo.FOREGROUND_SERVICE_TYPE_CONNECTED_DEVICE)
            } else {
                startForeground(ID, notification())
            }
            return true
        } catch (refusal: IllegalStateException) {
            // Only this one. Any other is a fault, such as a permission that the manifest lacks.
            if (Build.VERSION.SDK_INT < Build.VERSION_CODES.S || refusal !is ForegroundServiceStartNotAllowedException) {
                throw refusal
            }
            Log.w(ServiceHolder.TAG, "not allowed in the foreground", refusal)
            return false
        }
    }

    /**
     * **Never `START_STICKY`.** Android would start the service again with the app off the screen, where it may not go
     * to the foreground, and would try that forever.
     */
    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        when (intent?.action) {
            STOP -> holder.stop()
            // Since Android 14 the person can swipe the notification away. It is there while the session is.
            SHOW -> show()
        }
        return START_NOT_STICKY
    }

    /** Swiping the app away is a clearer end than leaving it. */
    override fun onTaskRemoved(rootIntent: Intent?) = holder.stop()

    /** Ends the service, whose session is closed. */
    fun finish() {
        showing?.cancel()
        stopForeground(STOP_FOREGROUND_REMOVE)
        stopSelf()
    }

    override fun onDestroy() {
        showing?.cancel()
        holder.lost(this)
        super.onDestroy()
    }

    override fun onBind(intent: Intent?): IBinder? = null

    private fun notification(): Notification {
        getSystemService(NotificationManager::class.java).createNotificationChannel(
            NotificationChannel(CHANNEL, getString(R.string.notification_title), NotificationManager.IMPORTANCE_LOW)
                .apply { description = getString(R.string.channel_description) },
        )
        val isOnline = app.model.connection.value?.online == true
        val open = PendingIntent.getActivity(this, 0, Intent(this, MainActivity::class.java), FLAGS)
        val stop = Notification.Action.Builder(
            Icon.createWithResource(this, R.drawable.ic_stop), getString(R.string.stop), command(STOP),
        )
        return Notification.Builder(this, CHANNEL)
            .setContentTitle(getString(R.string.notification_title))
            .setContentText(getString(if (isOnline) R.string.notification_online else R.string.notification_offline))
            .setSmallIcon(R.drawable.ic_note)
            .setColor(LightPalette.action.toArgb())
            .setContentIntent(open)
            .setOngoing(true)
            .setOnlyAlertOnce(true)
            .setDeleteIntent(command(SHOW))
            .addAction(stop.build())
            .build()
    }

    private fun command(action: String): PendingIntent =
        PendingIntent.getService(this, 0, Intent(this, ConnectionService::class.java).setAction(action), FLAGS)

    private companion object {
        const val ID = 1
        const val CHANNEL = "connection"
        const val STOP = "com.rrgmc.ckkaraoke.STOP"
        const val SHOW = "com.rrgmc.ckkaraoke.SHOW"
        const val FLAGS = PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT
    }
}
