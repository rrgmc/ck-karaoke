package com.rrgmc.ckkaraoke.gallery

import androidx.compose.runtime.Composable

/**
 * Every shared piece with its samples.
 *
 * **A new piece gets an entry here**, and then the pictures and the accessibility test include it.
 * `inset` is false for a piece that brings its own margin, as a row does.
 */
internal enum class GalleryPage(val inset: Boolean = true, val samples: @Composable () -> Unit) {
    Look(samples = { LookSamples() }),
    Buttons(samples = { ButtonSamples() }),
    Songs(inset = false, { SongRowSamples() }),
    Names(inset = false, { NameRowSamples() }),
    Queue(inset = false, { QueueRowSamples() }),
    Filters(samples = { FilterSamples() }),
    Search(samples = { SearchSamples() }),
    Now(samples = { NowSamples() }),
    Away(samples = { AwaySamples() }),
    Bar(inset = false, { PlayerBarSamples() }),
    Banners(inset = false, { BannerSamples() }),
    States(samples = { StateSamples() }),
    Folders(samples = { FolderSamples() }),

    /** The pieces together, as the app will hold them. It fills the window, so it has no picture of its own. */
    Screen(inset = false, { ScreenSample() }),
}
