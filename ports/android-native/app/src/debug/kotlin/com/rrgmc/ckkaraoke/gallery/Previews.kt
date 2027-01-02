package com.rrgmc.ckkaraoke.gallery

import android.content.res.Configuration
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Surface
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import com.rrgmc.ckkaraoke.theme.CkTheme

/** The looks that every piece is checked in. */
@Preview(name = "Light")
@Preview(name = "Dark", uiMode = Configuration.UI_MODE_NIGHT_YES)
@Preview(name = "Large text", fontScale = 1.3f)
@Preview(name = "Largest text", fontScale = 2f)
private annotation class Looks

@Preview(name = "Wide, light", widthDp = 1000)
@Preview(name = "Wide, dark", widthDp = 1000, uiMode = Configuration.UI_MODE_NIGHT_YES)
private annotation class WideLooks

/** A page's samples, on the app's ground. */
@Composable
internal fun GalleryPage.Samples(modifier: Modifier = Modifier) {
    Surface(modifier) {
        Box(if (inset) Modifier.padding(16.dp) else Modifier) { samples() }
    }
}

@Composable
private fun Page(page: GalleryPage) = CkTheme { page.Samples() }

@Looks @Composable
private fun LookPreview() = Page(GalleryPage.Look)

@Looks @Composable
private fun ButtonsPreview() = Page(GalleryPage.Buttons)

@Looks @Composable
private fun SongsPreview() = Page(GalleryPage.Songs)

@Looks @Composable
private fun NamesPreview() = Page(GalleryPage.Names)

@Looks @Composable
private fun QueuePreview() = Page(GalleryPage.Queue)

@Looks @Composable
private fun FiltersPreview() = Page(GalleryPage.Filters)

@Looks @Composable
private fun SearchPreview() = Page(GalleryPage.Search)

@Looks @Composable
private fun NowPreview() = Page(GalleryPage.Now)

@Looks @Composable
private fun AwayPreview() = Page(GalleryPage.Away)

@Looks @WideLooks @Composable
private fun BarPreview() = Page(GalleryPage.Bar)

@Looks @WideLooks @Composable
private fun BannersPreview() = Page(GalleryPage.Banners)

@Looks @Composable
private fun StatesPreview() = Page(GalleryPage.States)

@Looks @Composable
private fun FoldersPreview() = Page(GalleryPage.Folders)
