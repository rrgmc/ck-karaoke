package com.rrgmc.ckkaraoke.pieces

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.rrgmc.ckkaraoke.theme.palette
import com.rrgmc.ckkaraoke.words.words

/** Everything that the player's controls can ask for. */
sealed interface PlayerAction {
    data object Pause : PlayerAction
    data object Next : PlayerAction
    data object Skip : PlayerAction
    data object Stop : PlayerAction
    data object Repeat : PlayerAction

    /** One step up or down, as 1 or -1. */
    data class Key(val by: Int) : PlayerAction
    data object KeyReset : PlayerAction
    data class Tempo(val by: Int) : PlayerAction
    data object TempoReset : PlayerAction

    /** To one of [Mixer.levels]. */
    data class Song(val level: Int) : PlayerAction
    data class Mic(val level: Int) : PlayerAction
    data class Echo(val level: Int) : PlayerAction
    data object Melody : PlayerAction
}

/** One function takes them all, and returns when the unit has answered. */
typealias PlayerHandler = suspend (PlayerAction) -> Unit

/** The song that plays. */
data class NowPlaying(
    val title: String,
    val artist: String? = null,
    /** Such as `#1001`. */
    val number: String? = null,
    /** How long it has played, such as `1:12`. The unit does not say how long a song is. */
    val position: String? = null,
    /** The lines that the singer sees now. */
    val lyrics: List<String> = emptyList(),
)

/** How the song sounds. A level is none when the unit has not told it. */
data class Mixer(
    val key: Int,
    val tempo: Int,
    val song: Int?,
    val mic: Int?,
    val echo: Int?,
    /** The levels that the unit knows, from the lowest to the highest. It takes no other. */
    val levels: List<Int>,
    /** How far the key and the tempo go. */
    val steps: IntRange,
)

/** Everything on the *Now* card. */
data class Player(
    /** None while nothing plays. */
    val now: NowPlaying?,
    /** The title of the first song in the queue, for while nothing plays. */
    val next: String? = null,
    val isFavorite: Boolean = false,
    /** Without it there is no *Next*, and no sound control. A queue manager offers neither. */
    val mixer: Mixer? = null,
)

/**
 * The song with its time and lyrics, the transport, and the controls that change how it sounds.
 *
 * What the app may not do is left out of the [player], and is not drawn. [refusal] is why nothing can be pressed
 * now, such as the unit being away. The controls are then gray, and TalkBack says it.
 */
@Composable
fun NowCard(
    player: Player,
    act: PlayerHandler,
    modifier: Modifier = Modifier,
    star: (() -> Unit)? = null,
    filing: @Composable () -> Unit = {},
    refusal: String? = null,
) {
    Column(modifier.fillMaxWidth()) {
        SongHead(player, star, filing)
        TransportTiles(act, Modifier.padding(top = 12.dp, bottom = 14.dp), hasNext = player.mixer != null, refusal)
        if (player.mixer != null) MixerRows(player.mixer, act, refusal)
    }
}

@Composable
private fun SongHead(player: Player, star: (() -> Unit)?, filing: @Composable () -> Unit) {
    val now = player.now
    Column(Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
        NowPlayingText(
            now,
            player.next,
            Modifier.fillMaxWidth(),
            titleStyle = MaterialTheme.typography.headlineSmall,
            isCentered = true,
        )
        if (now == null) return@Column
        FlowRow(
            horizontalArrangement = Arrangement.spacedBy(16.dp, Alignment.CenterHorizontally),
            itemVerticalAlignment = Alignment.CenterVertically,
        ) {
            if (now.position != null) Text(now.position, style = MaterialTheme.typography.displaySmall)
            if (star != null) StarButton(player.isFavorite, star, filing = filing)
        }
        Lyrics(now.lyrics, Modifier.padding(top = 6.dp))
    }
}

/** What plays, or what comes next while nothing does. */
@Composable
internal fun NowPlayingText(
    now: NowPlaying?,
    next: String?,
    modifier: Modifier = Modifier,
    titleStyle: TextStyle = MaterialTheme.typography.titleMedium,
    isCentered: Boolean = false,
    maxLines: Int = Int.MAX_VALUE,
) {
    val align = if (isCentered) TextAlign.Center else TextAlign.Start
    val under = when {
        now != null -> listOfNotNull(now.artist, now.number).filter { it.isNotEmpty() }.joinToString("  ")
        next != null -> words("Up next: %s", next)
        else -> words("Queue a song to start")
    }
    Column(
        modifier.semantics(mergeDescendants = true) {},
        horizontalAlignment = if (isCentered) Alignment.CenterHorizontally else Alignment.Start,
    ) {
        Text(
            now?.title ?: words("Nothing playing"),
            color = if (now == null) palette.textDim else palette.text,
            fontWeight = FontWeight.SemiBold,
            maxLines = maxLines,
            overflow = TextOverflow.Ellipsis,
            style = titleStyle,
            textAlign = align,
        )
        Text(
            under,
            color = palette.textDim,
            maxLines = maxLines,
            overflow = TextOverflow.Ellipsis,
            style = MaterialTheme.typography.bodyMedium,
            textAlign = align,
        )
    }
}

/**
 * The lines of the lyrics. The room for two stays while there are none, so that the buttons under them do not move
 * away from a finger between two verses.
 */
@Composable
fun Lyrics(lines: List<String>, modifier: Modifier = Modifier) {
    val style = MaterialTheme.typography.bodyLarge
    val room = with(LocalDensity.current) { (style.lineHeight * 2).toDp() }
    Column(
        modifier.fillMaxWidth().heightIn(min = room).semantics(mergeDescendants = true) {},
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        lines.forEach { Text(it, color = palette.now, style = style, textAlign = TextAlign.Center) }
    }
}
