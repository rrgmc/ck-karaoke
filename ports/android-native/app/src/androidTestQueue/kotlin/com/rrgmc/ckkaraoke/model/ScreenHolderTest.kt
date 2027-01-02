package com.rrgmc.ckkaraoke.model

import android.content.pm.PackageManager
import android.os.SystemClock
import androidx.test.ext.junit.runners.AndroidJUnit4
import java.net.InetAddress
import java.net.ServerSocket
import java.net.SocketException
import java.util.concurrent.atomic.AtomicInteger
import kotlin.concurrent.thread
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith

/** CK Queue Remote asks the queue manager while it is on the screen, and has nothing that lasts longer. */
@RunWith(AndroidJUnit4::class)
class ScreenHolderTest {
    private val phone = Phone()

    /** It counts who asks, and answers nobody. */
    private val manager = ServerSocket(0, 50, InetAddress.getByName("127.0.0.1"))
    private val questions = AtomicInteger()

    init {
        thread {
            try {
                while (true) manager.accept().use { questions.incrementAndGet() }
            } catch (_: SocketException) {
                // The test is over.
            }
        }
    }

    @After
    fun tearDown() {
        phone.finish()
        manager.close()
    }

    private fun waitForQuestion() {
        val before = questions.get()
        until("the app asks") { questions.get() > before }
    }

    @Test
    fun itAsksWhileItIsOnTheScreen() {
        phone.start("127.0.0.1:${manager.localPort}")
        waitForQuestion()
        phone.goHome()
        until("the connection is closed") { !phone.model.isConnecting.value }
        SystemClock.sleep(1_000)
        val before = questions.get()
        SystemClock.sleep(6_000)
        assertEquals("nobody asks off the screen", before, questions.get())
        phone.open()
        waitForQuestion()
    }

    @Test
    fun turningThePhoneKeepsIt() {
        phone.start("127.0.0.1:${manager.localPort}")
        waitForQuestion()
        phone.turn()
        assertTrue(phone.model.isConnecting.value)
        waitForQuestion()
    }

    @Test
    fun thereIsNoServiceAndNoPermissionForOne() {
        val about = phone.app.packageManager.getPackageInfo(
            phone.app.packageName, PackageManager.GET_SERVICES or PackageManager.GET_PERMISSIONS,
        )
        assertNull(about.services)
        val extra = about.requestedPermissions.orEmpty().filter {
            "FOREGROUND_SERVICE" in it || "POST_NOTIFICATIONS" in it || "MULTICAST" in it
        }
        assertEquals(emptyList<String>(), extra)
    }
}
