// Written by internal/cmd/gennative.

package com.rrgmc.ckkaraoke.theme

import androidx.compose.ui.graphics.Color

/** The app's colors, named by what they are for. Each flavor has its LightPalette and DarkPalette. */
class Palette(
    /** The ground of a screen. */
    val screen: Color,
    /** A plain button, a field, a badge or a tile on the ground. */
    val surface: Color,
    /** `surface` while it is pressed. */
    val surfacePressed: Color,
    /** What stands above the screen: a sheet, a menu, a banner. */
    val raised: Color,
    /** A line between rows, and the empty part of a bar or slider. It never carries meaning alone. */
    val divider: Color,
    /** Words. */
    val text: Color,
    /** Words of less weight, and the mark on a plain button. */
    val textDim: Color,
    /** This is happening now, in words: a switch that is on, a warning, a favorite. */
    val now: Color,
    /** The same as a shape: the star, a folder, the part of the song that has played. */
    val nowMark: Color,
    /** The tint behind a switch that is on, and the band above the favorites. */
    val nowSoft: Color,
    /** `nowSoft` while it is pressed. */
    val nowSoftPressed: Color,
    /** A bright amber fill, always with `onNowFill` on it. As a mark on its own, use `nowMark`. */
    val nowFill: Color,
    /** Words and marks on `nowFill`. */
    val onNowFill: Color,
    /** A fault, or an action that removes something. */
    val alert: Color,
    /** Words and marks on `alert` as a fill. */
    val onAlert: Color,
    /** The tint behind a button that removes something, and behind the offline banner. */
    val alertSoft: Color,
    /** `alertSoft` while it is pressed. */
    val alertSoftPressed: Color,
    /** It worked, or the unit answers. */
    val good: Color,
    /** The tint behind a badge that says so. */
    val goodSoft: Color,
    /** This can be pressed: the fill of the main button, the selected tab, a slider. */
    val action: Color,
    /** `action` as a fill, while it is pressed. */
    val actionPressed: Color,
    /** Words and marks on `action`. */
    val onAction: Color,
    /** The tint behind every other button. */
    val actionSoft: Color,
    /** `actionSoft` while it is pressed. */
    val actionSoftPressed: Color,
    /** Words that can be pressed, and what stands on `actionSoft`. */
    val actionText: Color,
)
