package com.rrgmc.ckkaraoke.model

import android.accessibilityservice.AccessibilityService.GLOBAL_ACTION_HOME
import android.app.Activity
import android.app.ActivityManager
import android.app.Application
import android.app.UiAutomation
import android.content.Intent
import android.os.Bundle
import android.os.SystemClock
import android.view.accessibility.AccessibilityNodeInfo
import androidx.test.platform.app.InstrumentationRegistry
import com.rrgmc.ckkaraoke.CkApplication
import com.rrgmc.ckkaraoke.MainActivity
import java.util.UUID
import kotlin.time.Duration
import kotlin.time.Duration.Companion.seconds
import org.junit.Assert.fail

/** An address of the phone itself, where nothing answers. **Without an address the app searches the network.** */
internal const val NOWHERE = "127.0.0.1:9"

/** The app on the phone, as a person handles it. */
internal class Phone {
    private val instrumentation = InstrumentationRegistry.getInstrumentation()
    private val automation = instrumentation.uiAutomation
    private var intent: Intent? = null

    val app = instrumentation.targetContext.applicationContext as CkApplication
    val model = app.model

    /** How many windows were made, and how many of them are on the screen. */
    @Volatile var windows = 0
        private set
    @Volatile var onScreen = 0
        private set

    private val watch = object : Application.ActivityLifecycleCallbacks {
        override fun onActivityCreated(activity: Activity, state: Bundle?) { if (activity is MainActivity) windows++ }
        override fun onActivityStarted(activity: Activity) { if (activity is MainActivity) onScreen++ }
        override fun onActivityStopped(activity: Activity) { if (activity is MainActivity) onScreen-- }
        override fun onActivityResumed(activity: Activity) {}
        override fun onActivityPaused(activity: Activity) {}
        override fun onActivitySaveInstanceState(activity: Activity, state: Bundle) {}
        override fun onActivityDestroyed(activity: Activity) {}
    }

    init {
        app.registerActivityLifecycleCallbacks(watch)
    }

    /** Starts the app with a data folder of its own. */
    fun start(address: String, hold: Duration = 600.seconds, isDemo: Boolean = false) {
        require(address.isNotEmpty())
        intent = Intent(app, MainActivity::class.java)
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            .putExtra("address", address)
            .putExtra("folder", "test-${UUID.randomUUID()}")
            .putExtra("hold", hold.inWholeSeconds.toInt())
            .putExtra("demo", isDemo)
        open()
    }

    /** Brings the app to the screen. */
    fun open() {
        app.startActivity(requireNotNull(intent))
        until("the app is on the screen") { onScreen == 1 }
    }

    fun goHome() {
        automation.performGlobalAction(GLOBAL_ACTION_HOME)
        until("the app has left the screen") { onScreen == 0 }
    }

    fun turn() {
        val before = windows
        automation.setRotation(UiAutomation.ROTATION_FREEZE_90)
        until("the window was made again") { windows > before && onScreen == 1 }
    }

    /** What swiping it out of the list of recent apps does, except that the process stays for the test. */
    fun swipeAway() {
        app.getSystemService(ActivityManager::class.java).appTasks.forEach { it.finishAndRemoveTask() }
        until("the app has left the screen") { onScreen == 0 }
    }

    /** Presses the button with this ID when it is there within [limit]. */
    fun press(id: String, limit: Duration): Boolean {
        val end = SystemClock.elapsedRealtime() + limit.inWholeMilliseconds
        while (SystemClock.elapsedRealtime() < end) {
            val button = automation.rootInActiveWindow?.findAccessibilityNodeInfosByViewId(id)?.firstOrNull()
            if (button?.performAction(AccessibilityNodeInfo.ACTION_CLICK) == true) return true
            SystemClock.sleep(100)
        }
        return false
    }

    fun grant(permission: String) = automation.grantRuntimePermission(app.packageName, permission)

    /** Leaves nothing behind for the next test. */
    fun finish() {
        automation.setRotation(UiAutomation.ROTATION_UNFREEZE)
        swipeAway()
        until("the connection is closed") { !model.isConnecting.value }
        app.unregisterActivityLifecycleCallbacks(watch)
    }
}

internal fun until(what: String, limit: Duration = 15.seconds, isSo: () -> Boolean) {
    val end = SystemClock.elapsedRealtime() + limit.inWholeMilliseconds
    while (!isSo()) {
        if (SystemClock.elapsedRealtime() > end) fail("not within $limit: $what")
        SystemClock.sleep(20)
    }
}
