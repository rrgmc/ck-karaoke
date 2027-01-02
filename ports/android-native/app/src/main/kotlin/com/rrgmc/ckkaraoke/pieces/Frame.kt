package com.rrgmc.ckkaraoke.pieces

import androidx.annotation.DrawableRes
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.WindowInsetsSides
import androidx.compose.foundation.layout.add
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.displayCutout
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawing
import androidx.compose.foundation.layout.systemBars
import androidx.compose.foundation.layout.union
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Badge
import androidx.compose.material3.BadgedBox
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarDefaults
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.NavigationDrawerItem
import androidx.compose.material3.NavigationItemIconPosition
import androidx.compose.material3.NavigationRail
import androidx.compose.material3.NavigationRailItem
import androidx.compose.material3.Scaffold
import androidx.compose.material3.ShortNavigationBar
import androidx.compose.material3.ShortNavigationBarItem
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalWindowInfo
import androidx.compose.ui.semantics.paneTitle
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import com.rrgmc.ckkaraoke.theme.palette

/** A screen that the tabs or the sidebar lead to. [id] is whatever the app knows it by. */
data class Place(
    val id: Any,
    val title: String,
    @param:DrawableRes val icon: Int,
    /** A number beside the icon, such as the songs in the queue. Nothing is drawn for zero. */
    val count: Int = 0,
    /** Whether this screen has to say that something is wrong. */
    val hasAlert: Boolean = false,
)

/**
 * The whole window: the [screen], and the way to every other one.
 *
 * On a phone the [tabs] are along the bottom. In a tablet's window the [entries] are a sidebar, with the
 * [playerBar] along the bottom. [screen] draws up to the edges, keeps its own words away from them, and is told
 * whether there is a sidebar. It keeps what is on it when the window changes from one layout to the other.
 */
@Composable
fun AppFrame(
    tabs: List<Place>,
    entries: List<Place>,
    isShown: (Place) -> Boolean,
    show: (Place) -> Unit,
    notices: SnackbarHostState,
    playerBar: @Composable (WindowInsets) -> Unit,
    modifier: Modifier = Modifier,
    screen: @Composable (hasSidebar: Boolean) -> Unit,
) {
    val hasSidebar = hasRoomForSidebar
    Scaffold(
        modifier.fillMaxSize(),
        bottomBar = {
            if (hasSidebar) {
                playerBar(barInsets.only(WindowInsetsSides.Bottom + WindowInsetsSides.Horizontal))
            } else {
                TabBar(tabs, isShown, show)
            }
        },
        contentWindowInsets = WindowInsets(),
    ) { inside ->
        Row(Modifier.fillMaxSize().padding(inside).consumeWindowInsets(inside)) {
            if (hasSidebar) Sidebar(entries, isShown, show)
            // The sidebar is between the screen and that edge.
            val taken = if (hasSidebar) WindowInsets.safeDrawing.only(WindowInsetsSides.Start) else WindowInsets()
            Box(Modifier.weight(1f).fillMaxHeight().consumeWindowInsets(taken)) {
                screen(hasSidebar)
                // Above the navigation bar and above the keyboard: a refusal must be seen in a search.
                val edges = WindowInsets.safeDrawing.only(WindowInsetsSides.Bottom + WindowInsetsSides.Horizontal)
                NoticeHost(notices, Modifier.align(Alignment.BottomCenter).windowInsetsPadding(edges))
            }
        }
    }
}

/** The system's bars and the camera's hole, and not the keyboard, which covers the player. */
private val barInsets: WindowInsets
    @Composable get() = WindowInsets.systemBars.union(WindowInsets.displayCutout)

@Composable
private fun PlaceIcon(place: Place) = BadgedBox({
    if (place.hasAlert) {
        Badge(containerColor = palette.alert, contentColor = palette.onAlert) { Text("!") }
    } else if (place.count > 0) {
        Count(place.count)
    }
}) { Mark(place.icon, size = 24.dp) }

/** In the app's color: red would say that something is wrong. */
@Composable
private fun Count(count: Int) =
    Badge(containerColor = palette.action, contentColor = palette.onAction) { Text(count.toString()) }

/** The tabs of a phone. On its side they are lower, with the names beside the icons. */
@Composable
fun TabBar(tabs: List<Place>, isShown: (Place) -> Boolean, show: (Place) -> Unit) {
    val window = LocalWindowInfo.current.containerDpSize
    if (window.height < 480.dp && !largeText) {
        ShortNavigationBar {
            tabs.forEach { tab ->
                ShortNavigationBarItem(
                    selected = isShown(tab),
                    onClick = { show(tab) },
                    icon = { PlaceIcon(tab) },
                    label = { Text(tab.title) },
                    iconPosition = NavigationItemIconPosition.Start,
                )
            }
        }
    } else {
        // Material keeps eight between the tabs, and a name touches neither the next one nor the edge.
        val room = (window.width - 12.dp - 8.dp * (tabs.size - 1)) / tabs.size - 10.dp
        val style = nameStyle(tabs.map { it.title }, room)
        // The names of the first and the last tab stand at the edges of the screen.
        NavigationBar(windowInsets = NavigationBarDefaults.windowInsets.add(WindowInsets(left = 6.dp, right = 6.dp))) {
            tabs.forEach { tab ->
                NavigationBarItem(
                    selected = isShown(tab),
                    onClick = { show(tab) },
                    icon = { PlaceIcon(tab) },
                    label = { Text(tab.title, maxLines = 1, style = style) },
                )
            }
        }
    }
}

/** The way to every screen: the names beside their icons where the window is wide, and under them where not. */
@Composable
fun Sidebar(entries: List<Place>, isShown: (Place) -> Boolean, show: (Place) -> Unit) {
    val insets = barInsets.only(WindowInsetsSides.Vertical + WindowInsetsSides.Start)
    if (LocalWindowInfo.current.containerDpSize.width >= 840.dp) {
        WideSidebar(entries, isShown, show, insets)
    } else {
        Rail(entries, isShown, show, insets)
    }
}

@Composable
private fun WideSidebar(
    entries: List<Place>,
    isShown: (Place) -> Boolean,
    show: (Place) -> Unit,
    insets: WindowInsets,
) = Surface(Modifier.fillMaxHeight(), color = palette.surface) {
    Column(
        Modifier
            .windowInsetsPadding(insets)
            .width(232.dp)
            .verticalScroll(rememberScrollState())
            .selectableGroup()
            .padding(12.dp),
        Arrangement.spacedBy(4.dp),
    ) {
        entries.forEach { entry ->
            NavigationDrawerItem(
                label = { Text(entry.title) },
                selected = isShown(entry),
                onClick = { show(entry) },
                icon = { Mark(entry.icon, size = 24.dp) },
                badge = if (entry.count > 0) ({ Count(entry.count) }) else null,
            )
        }
    }
}

@Composable
private fun Rail(
    entries: List<Place>,
    isShown: (Place) -> Boolean,
    show: (Place) -> Unit,
    insets: WindowInsets,
) {
    // The rail is 80 wide.
    val style = nameStyle(entries.map { it.title }, room = 72.dp)
    NavigationRail(containerColor = palette.surface, windowInsets = insets) {
        Column(
            Modifier.verticalScroll(rememberScrollState()),
            Arrangement.spacedBy(8.dp),
            Alignment.CenterHorizontally,
        ) {
            entries.forEach { entry ->
                NavigationRailItem(
                    selected = isShown(entry),
                    onClick = { show(entry) },
                    icon = { PlaceIcon(entry) },
                    label = { Text(entry.title, maxLines = 1, style = style) },
                )
            }
        }
    }
}

/**
 * The screen of a tab. **It has no title bar**: the chosen tab names it already, at the bottom or at the side,
 * and on a phone the rows need the height. [title] is what TalkBack says when the screen comes.
 */
@Composable
fun TabPage(title: String, modifier: Modifier = Modifier, content: @Composable ColumnScope.() -> Unit) = Column(
    modifier.fillMaxSize().semantics { paneTitle = title }.windowInsetsPadding(WindowInsets.safeDrawing),
    content = content,
)
