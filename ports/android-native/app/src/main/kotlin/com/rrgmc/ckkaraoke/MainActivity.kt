package com.rrgmc.ckkaraoke

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.material3.Surface
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import com.rrgmc.ckkaraoke.pieces.EmptyState
import com.rrgmc.ckkaraoke.theme.CkTheme

/** The app's one window. It says that there is nothing to see, until the Go core and the screens are here. */
class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        setContent {
            CkTheme {
                Surface(Modifier.fillMaxSize()) {
                    Box(Modifier.safeDrawingPadding(), Alignment.Center) {
                        EmptyState(R.drawable.ic_note, stringResource(R.string.no_screens))
                    }
                }
            }
        }
    }
}
