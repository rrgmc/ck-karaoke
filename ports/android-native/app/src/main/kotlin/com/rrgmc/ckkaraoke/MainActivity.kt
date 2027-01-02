package com.rrgmc.ckkaraoke

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.material3.Surface
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import com.rrgmc.ckkaraoke.model.Start
import com.rrgmc.ckkaraoke.pieces.EmptyState
import com.rrgmc.ckkaraoke.pieces.Offer
import com.rrgmc.ckkaraoke.theme.CkTheme
import com.rrgmc.ckkaraoke.words.LocalWords
import com.rrgmc.ckkaraoke.words.words
import kotlinx.coroutines.launch

/**
 * The app's one window. It says how the connection is, until the screens are here.
 *
 * It tells the [CkApplication] when it is on the screen, and owns nothing that a connection needs.
 */
class MainActivity : ComponentActivity() {
    private val app get() = application as CkApplication

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        Start.of(intent, this)?.let(app::startAs)
        app.holder.prepare(this, isNew = savedInstanceState == null)
        setContent {
            val words by app.model.words.collectAsState()
            CompositionLocalProvider(LocalWords provides words) {
                CkTheme {
                    Surface(Modifier.fillMaxSize()) {
                        Box(Modifier.safeDrawingPadding(), Alignment.Center) { ConnectionState(app) }
                    }
                }
            }
        }
    }

    override fun onStart() {
        super.onStart()
        app.appears(this)
    }

    override fun onStop() {
        // After turning the phone, another window takes its place at once.
        if (!isChangingConfigurations) app.leaves(this)
        super.onStop()
    }
}

/** What stands in the place of the screens. */
@Composable
private fun ConnectionState(app: CkApplication) {
    val model = app.model
    val connection by model.connection.collectAsState()
    val isConnecting by model.isConnecting.collectAsState()
    val isDemo = model.app.collectAsState().value?.demo == true
    val offersDemo = model.app.collectAsState().value?.offersDemo == true
    val scope = rememberCoroutineScope()
    val offer = when {
        !isConnecting -> Offer(stringResource(R.string.connect)) { app.connect() }
        isDemo -> Offer(words("Leave the demo")) { scope.launch { model.run { stopDemo() } } }
        offersDemo -> Offer(words("Try the demo")) { scope.launch { model.run { startDemo() } } }
        else -> null
    }
    EmptyState(
        R.drawable.ic_note,
        listOfNotNull(connection?.title, words("Demo").takeIf { isDemo }).joinToString(" · "),
        hint = listOfNotNull(connection?.said?.ifEmpty { connection?.hint }, stringResource(R.string.no_screens))
            .joinToString("\n\n"),
        offer = offer,
    )
}
