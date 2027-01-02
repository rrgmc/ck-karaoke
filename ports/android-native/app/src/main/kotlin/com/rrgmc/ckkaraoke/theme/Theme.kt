package com.rrgmc.ckkaraoke.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.ColorScheme
import androidx.compose.material3.LocalContentColor
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.runtime.staticCompositionLocalOf

private val LocalPalette = staticCompositionLocalOf { LightPalette }

/** The generated colors, in the set that is on. */
val palette: Palette
    @Composable @ReadOnlyComposable get() = LocalPalette.current

/**
 * The app's colors, for every piece and for Material's own controls.
 *
 * **No color comes from the wallpaper.** The accent of the app means *this can be pressed* and amber means
 * *this is happening now*, and the wallpaper's colors would remove both.
 */
@Composable
fun CkTheme(dark: Boolean = isSystemInDarkTheme(), content: @Composable () -> Unit) {
    val palette = if (dark) DarkPalette else LightPalette
    MaterialTheme(colorScheme = palette.scheme(dark), typography = CkTypography) {
        CompositionLocalProvider(
            LocalPalette provides palette,
            LocalContentColor provides palette.text,
            content = content,
        )
    }
}

/**
 * The sizes of the text, which are Material's:
 *
 * | Style | For |
 * |---|---|
 * | `headlineSmall` | the song on the Now card |
 * | `titleLarge` | the heading of a part of a screen, or of a sheet |
 * | `titleMedium` | the song in the player bar |
 * | `bodyLarge` | the first line of a row, and a control's name |
 * | `bodyMedium` | the second line of a row, and a sentence |
 * | `labelLarge` | a button, a filter |
 * | `labelMedium` | the name under an icon |
 *
 * `displaySmall` is the time of the song. Its figures have one width, so that it does not shake as it counts.
 */
private val CkTypography = Typography().run {
    copy(displaySmall = headlineMedium.copy(fontFeatureSettings = "tnum"))
}

/** The table, under Material's names. A menu, a sheet or a dialog then needs no colors of its own. */
private fun Palette.scheme(dark: Boolean): ColorScheme {
    val other = if (dark) LightPalette else DarkPalette
    return (if (dark) darkColorScheme() else lightColorScheme()).copy(
        primary = action,
        onPrimary = onAction,
        primaryContainer = actionSoft,
        onPrimaryContainer = actionText,
        inversePrimary = other.action,
        secondary = actionText,
        onSecondary = onAction,
        secondaryContainer = actionSoft,
        onSecondaryContainer = actionText,
        tertiary = now,
        onTertiary = raised,
        tertiaryContainer = nowSoft,
        onTertiaryContainer = now,
        background = screen,
        onBackground = text,
        surface = screen,
        onSurface = text,
        surfaceVariant = surface,
        onSurfaceVariant = textDim,
        // What stands higher is lighter in the dark set already, so no tint goes over it.
        surfaceTint = raised,
        inverseSurface = other.raised,
        inverseOnSurface = other.text,
        error = alert,
        onError = onAlert,
        errorContainer = alertSoft,
        onErrorContainer = alert,
        outline = textDim,
        outlineVariant = divider,
        surfaceBright = raised,
        surfaceDim = surface,
        surfaceContainerLowest = screen,
        surfaceContainerLow = raised,
        surfaceContainer = raised,
        surfaceContainerHigh = raised,
        surfaceContainerHighest = surface,
    )
}
