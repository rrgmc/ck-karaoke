package com.rrgmc.ckkaraoke.model

import android.Manifest
import android.app.ActivityManager
import android.app.Notification
import android.app.NotificationManager
import android.content.pm.PackageManager
import android.os.SystemClock
import androidx.test.ext.junit.runners.AndroidJUnit4
import androidx.test.platform.app.InstrumentationRegistry
import java.net.Socket
import kotlin.time.Duration
import kotlin.time.Duration.Companion.seconds
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Assume.assumeNotNull
import org.junit.Assume.assumeTrue
import org.junit.FixMethodOrder
import org.junit.Test
import org.junit.runner.RunWith
import org.junit.runners.MethodSorters

/**
 * The service keeps the session to the unit, and ends after it. The unit is the one of `internal/cmd/fakeunit` on the
 * computer, which `device.sh test` starts for an emulator. Without it these tests are skipped.
 *
 * The first test is for a phone where nobody has allowed notifications yet. The others then allow them, which nobody
 * can take back while the app runs.
 */
@RunWith(AndroidJUnit4::class)
@FixMethodOrder(MethodSorters.NAME_ASCENDING)
class ConnectionServiceTest {
    private val address: String? = InstrumentationRegistry.getArguments().getString("fakeunit")
    private val phone = Phone()

    /** The sessions that are open on the unit, and how many were ever opened. */
    private fun unit(): Pair<Int, Int> {
        val (host, port) = address!!.split(":")
        val line = Socket(host, port.toInt()).use { it.getInputStream().bufferedReader().readLine() }
        return line.split(" ").let { (open, opened) -> open.toInt() to opened.toInt() }
    }

    private fun isServiceOn(): Boolean {
        @Suppress("DEPRECATION") // For other apps alone.
        val services = phone.app.getSystemService(ActivityManager::class.java).getRunningServices(10)
        return services.any { it.service.className == ConnectionService::class.java.name && it.foreground }
    }

    private fun notification(): Notification? =
        phone.app.getSystemService(NotificationManager::class.java).activeNotifications.firstOrNull()?.notification

    /** Opens the app, and answers with the number of sessions that the unit has seen by then. */
    private fun connected(hold: Duration = 600.seconds, isAllowed: Boolean = true): Int {
        assumeNotNull(address)
        if (isAllowed) phone.grant(Manifest.permission.POST_NOTIFICATIONS)
        val before = unit()
        assertEquals("no session is left from before", 0, before.first)
        phone.start(address!!, hold)
        if (!isAllowed) assertTrue(phone.press(DENY, 10.seconds))
        waitForSession(before.second + 1)
        until("the service runs") { isServiceOn() }
        return before.second + 1
    }

    private fun waitForSession(number: Int) = until("session $number is open") {
        phone.model.connection.value?.online == true && unit() == 1 to number
    }

    /** The place is free, and it was free before the service ended. */
    private fun waitForEnd(limit: Duration = 15.seconds) {
        until("the service ends", limit) { !isServiceOn() }
        assertEquals("the unit keeps no place", 0, unit().first)
    }

    @After
    fun tearDown() {
        if (address == null) return
        phone.finish()
        until("the service ends") { !isServiceOn() }
    }

    @Test
    fun a_withoutTheNotificationAllWorks() {
        assumeNotNull(address)
        assumeTrue(
            "notifications are allowed already",
            phone.app.checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED,
        )
        val number = connected(hold = 4.seconds, isAllowed = false)
        phone.goHome()
        SystemClock.sleep(2_000)
        assertEquals(1 to number, unit())
        waitForEnd()
        phone.open()
        waitForSession(number + 1)
        assertTrue(isServiceOn())
    }

    @Test
    fun turningThePhoneKeepsTheSession() {
        // No time at all after leaving, so a window that seems to leave ends the session.
        val number = connected(hold = 1.seconds)
        phone.turn()
        SystemClock.sleep(3_000)
        assertEquals(1 to number, unit())
        assertTrue(phone.model.isConnecting.value)
    }

    @Test
    fun theSessionEndsSomeTimeAfterTheAppHasLeft() {
        val number = connected(hold = 5.seconds)
        phone.goHome()
        SystemClock.sleep(3_000)
        assertEquals("it is open before the time is over", 1 to number, unit())
        waitForEnd()
        phone.open()
        waitForSession(number + 1)
        until("the service runs again") { isServiceOn() }
    }

    @Test
    fun comingBackInTimeKeepsTheSession() {
        val number = connected(hold = 4.seconds)
        phone.goHome()
        SystemClock.sleep(2_000)
        phone.open()
        SystemClock.sleep(4_000)
        assertEquals(1 to number, unit())
        assertTrue(isServiceOn())
    }

    @Test
    fun stopEndsTheSession() {
        val number = connected()
        until("the notification says that it is connected") { notification()?.text == "Connected to the karaoke device" }
        phone.goHome()
        notification()!!.actions.single().actionIntent.send()
        waitForEnd()
        assertEquals(null, notification())
        phone.open()
        waitForSession(number + 1)
    }

    /** The person can open the notifications over the app. */
    @Test
    fun stopHoldsWhileTheAppIsOnTheScreen() {
        val number = connected()
        until("the notification is there") { notification() != null }
        notification()!!.actions.single().actionIntent.send()
        waitForEnd()
        phone.turn()
        SystemClock.sleep(1_000)
        assertFalse("turning the phone is no return", phone.model.isConnecting.value)
        InstrumentationRegistry.getInstrumentation().runOnMainSync { phone.app.connect() }
        waitForSession(number + 1)
        until("the service runs again") { isServiceOn() }
    }

    @Test
    fun swipingTheAppAwayEndsTheSession() {
        val number = connected()
        phone.swipeAway()
        waitForEnd()
        phone.open()
        waitForSession(number + 1)
    }

    /** The app comes back while the session still closes. */
    @Test
    fun comingBackDuringTheEnd() {
        connected()
        repeat(5) {
            phone.goHome()
            InstrumentationRegistry.getInstrumentation().runOnMainSync { (phone.app.holder as ServiceHolder).stop() }
            SystemClock.sleep(it * 100L)
            phone.open()
            until("it is connected") { phone.model.connection.value?.online == true && unit().first == 1 }
            until("the service runs") { isServiceOn() }
        }
        SystemClock.sleep(3_000)
        assertEquals(1, unit().first)
        assertTrue(isServiceOn())
    }

    private val Notification.text get() = extras.getCharSequence(Notification.EXTRA_TEXT)

    private companion object {
        const val DENY = "com.android.permissioncontroller:id/permission_deny_button"
    }
}
