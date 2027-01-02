package com.rrgmc.ckkaraoke.gallery

import androidx.compose.foundation.background
import androidx.compose.foundation.interaction.Interaction
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.PressInteraction
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.unit.dp
import com.rrgmc.ckkaraoke.R
import com.rrgmc.ckkaraoke.pieces.Banner
import com.rrgmc.ckkaraoke.pieces.BannerAction
import com.rrgmc.ckkaraoke.pieces.ButtonKind
import com.rrgmc.ckkaraoke.pieces.ButtonState
import com.rrgmc.ckkaraoke.pieces.CkButton
import com.rrgmc.ckkaraoke.pieces.CkField
import com.rrgmc.ckkaraoke.pieces.Confirm
import com.rrgmc.ckkaraoke.pieces.EmptyState
import com.rrgmc.ckkaraoke.pieces.ExtraSwitch
import com.rrgmc.ckkaraoke.pieces.FieldShape
import com.rrgmc.ckkaraoke.pieces.FilterChips
import com.rrgmc.ckkaraoke.pieces.FilterMenu
import com.rrgmc.ckkaraoke.pieces.FilterOption
import com.rrgmc.ckkaraoke.pieces.Folder
import com.rrgmc.ckkaraoke.pieces.FolderPicker
import com.rrgmc.ckkaraoke.pieces.Gap
import com.rrgmc.ckkaraoke.pieces.InsideHead
import com.rrgmc.ckkaraoke.pieces.LetterMenu
import com.rrgmc.ckkaraoke.pieces.ListHead
import com.rrgmc.ckkaraoke.pieces.LoadingState
import com.rrgmc.ckkaraoke.pieces.NameKind
import com.rrgmc.ckkaraoke.pieces.NameRow
import com.rrgmc.ckkaraoke.pieces.Notice
import com.rrgmc.ckkaraoke.pieces.NoticeSnackbar
import com.rrgmc.ckkaraoke.pieces.NowCard
import com.rrgmc.ckkaraoke.pieces.Offer
import com.rrgmc.ckkaraoke.pieces.PickerLines
import com.rrgmc.ckkaraoke.pieces.Player
import com.rrgmc.ckkaraoke.pieces.PlayerAction
import com.rrgmc.ckkaraoke.pieces.PlayerAwayBar
import com.rrgmc.ckkaraoke.pieces.PlayerBar
import com.rrgmc.ckkaraoke.pieces.QueueEntry
import com.rrgmc.ckkaraoke.pieces.QueueRow
import com.rrgmc.ckkaraoke.pieces.QueueStep
import com.rrgmc.ckkaraoke.pieces.RequestRow
import com.rrgmc.ckkaraoke.pieces.RoundButton
import com.rrgmc.ckkaraoke.pieces.RowAction
import com.rrgmc.ckkaraoke.pieces.RowAnswer
import com.rrgmc.ckkaraoke.pieces.RowLine
import com.rrgmc.ckkaraoke.pieces.SearchField
import com.rrgmc.ckkaraoke.pieces.SegmentSwitch
import com.rrgmc.ckkaraoke.pieces.Song
import com.rrgmc.ckkaraoke.pieces.SongRow
import com.rrgmc.ckkaraoke.pieces.TopTheme
import com.rrgmc.ckkaraoke.pieces.Unavailable
import com.rrgmc.ckkaraoke.pieces.isWide
import com.rrgmc.ckkaraoke.pieces.letters
import com.rrgmc.ckkaraoke.theme.palette
import com.rrgmc.ckkaraoke.words.words
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.launch

/** A button that somebody holds, for as long as it is on the screen. */
@Composable
private fun pressed(): MutableInteractionSource = remember {
    object : MutableInteractionSource {
        // Repeated for a button that starts to listen later.
        override val interactions = MutableStateFlow<Interaction>(PressInteraction.Press(Offset.Zero))

        override suspend fun emit(interaction: Interaction) = Unit

        override fun tryEmit(interaction: Interaction) = true
    }
}

/** The colors with their names, and the sizes of the text. */
@Composable
internal fun LookSamples() {
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        listOf(
            Triple("screen", palette.screen, palette.text),
            Triple("surface", palette.surface, palette.textDim),
            Triple("raised", palette.raised, palette.text),
            Triple("action", palette.action, palette.onAction),
            Triple("actionSoft", palette.actionSoft, palette.actionText),
            Triple("nowSoft", palette.nowSoft, palette.now),
            Triple("nowFill", palette.nowFill, palette.onNowFill),
            Triple("goodSoft", palette.goodSoft, palette.good),
            Triple("alertSoft", palette.alertSoft, palette.alert),
            Triple("alert", palette.alert, palette.onAlert),
        ).chunked(2).forEach { line ->
            Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                line.forEach { (name, ground, ink) ->
                    Text(name, Modifier.weight(1f).background(ground, FieldShape).padding(12.dp), ink)
                }
            }
        }
        with(MaterialTheme.typography) {
            Text("headlineSmall", style = headlineSmall)
            Text("1:12 displaySmall", style = displaySmall)
            Text("titleLarge", style = titleLarge)
            Text("titleMedium", style = titleMedium)
            Text("bodyLarge", style = bodyLarge)
            Text("bodyMedium", style = bodyMedium)
            Text("labelLarge", style = labelLarge)
            Text("labelMedium", style = labelMedium)
        }
    }
}

@Composable
internal fun ButtonSamples() {
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        ButtonKind.entries.forEach { kind ->
            val icon = when (kind) {
                ButtonKind.Main -> R.drawable.ic_plus
                ButtonKind.Soft -> R.drawable.ic_up
                ButtonKind.Plain -> R.drawable.ic_star
                ButtonKind.Now -> R.drawable.ic_star_on
                ButtonKind.Destructive -> R.drawable.ic_close
            }
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                CkButton(kind.name, {}, kind = kind)
                CkButton("Pressed", {}, kind = kind, interactionSource = pressed())
                CkButton("Disabled", {}, kind = kind, enabled = false)
                RoundButton(kind.name, icon, {}, kind = kind)
                RoundButton("Pressed", icon, {}, kind = kind, interactionSource = pressed())
                RoundButton("Disabled", icon, {}, kind = kind, enabled = false)
            }
        }
        ButtonState.entries.forEach { state ->
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                CkButton(state.name, {}, kind = ButtonKind.Main, state = state)
                CkButton(state.name, {}, state = state, icon = R.drawable.ic_download)
                RoundButton(state.name, R.drawable.ic_plus, {}, kind = ButtonKind.Main, state = state)
                RoundButton(state.name, R.drawable.ic_sync, {}, kind = ButtonKind.Soft, state = state)
            }
        }
        // It goes through the states, so that each change can be seen.
        var state by remember { mutableStateOf(ButtonState.Idle) }
        val scope = rememberCoroutineScope()
        CkButton(
            words("Try the demo"),
            {
                scope.launch {
                    state = ButtonState.Working
                    delay(1_500)
                    state = ButtonState.Done
                    delay(1_500)
                    state = ButtonState.Failed
                }
            },
            Modifier.fillMaxWidth(),
            ButtonKind.Main,
            state = state,
        )
        Unavailable(words("The device is offline.")) { enabled ->
            CkButton(words("Download"), {}, enabled = enabled)
        }
    }
}

@Composable
internal fun SongRowSamples() {
    // The switch is the one above a list. The first row answers, so that the star and the badge can be tried.
    var showsExtras by remember { mutableStateOf(false) }
    var isFavorite by remember { mutableStateOf(true) }
    var asking by remember { mutableStateOf(ButtonState.Idle) }
    var badge by remember { mutableStateOf<RowAnswer?>(null) }
    val scope = rememberCoroutineScope()
    val queued = words("queued")
    val extras = listOf(
        RowAction(words("Play next"), R.drawable.ic_up),
        RowAction(words("Play now"), R.drawable.ic_play),
    )
    val removal = RowAction(words("Remove from this folder"), R.drawable.ic_close, isDestructive = true)

    Column {
        ExtraSwitch(showsExtras, { showsExtras = it }, Modifier.padding(16.dp, 8.dp))
        SongRow(
            Song("Paper Lanterns", "The Tin Sparrows", "#1001", isFavorite),
            badge = badge,
            queue = {
                scope.launch {
                    asking = ButtonState.Working
                    delay(1_000)
                    asking = ButtonState.Idle
                    badge = RowAnswer(queued)
                    delay(RowAnswer.MILLISECONDS)
                    badge = null
                }
            },
            asking = asking,
            star = { isFavorite = !isFavorite },
            video = {},
            extras = if (showsExtras) extras else emptyList(),
        )
        RowLine()
        // With the ⋯ on, and in a folder.
        SongRow(
            Song("Rua Sem Fim", "Banda Maré Alta", "#2044", true),
            queue = {}, star = {}, video = {}, extras = extras, removal = removal,
        )
        RowLine()
        SongRow(
            Song("${Samples.LONG_TITLE} (Ao Vivo)", "${Samples.LONG_ARTIST} e Convidados", "#10388"),
            queue = {}, star = {}, video = {},
        )
        RowLine()
        listOf(
            RowAnswer(words("queued")),
            RowAnswer(words("next up"), RowAnswer.Level.Now),
            RowAnswer(words("sent"), RowAnswer.Level.Plain),
            RowAnswer(words("The device is offline."), RowAnswer.Level.Alert),
        ).forEach {
            SongRow(Song("Glass Mountain", "Copper Lake", "#88"), badge = it, queue = {}, star = {}, video = {})
            RowLine()
        }
        listOf(ButtonState.Working, ButtonState.Failed).forEach {
            SongRow(Song("Harbor", "Copper Lake", "#12"), queue = {}, asking = it, star = {}, video = {})
            RowLine()
        }
        // While the unit is away, and in the demo, whose songs are on no video site.
        SongRow(
            Song("Paper Moon", "Copper Lake", "#90"),
            queue = {}, queueRefusal = words("The device is offline."), star = {},
        )
        RowLine()
        SongRow(Song("No artist", number = "#91"), queue = {}, star = {})
    }
}

@Composable
internal fun NameRowSamples() {
    Column {
        NameRow(NameKind.Artist, "The Tin Sparrows", words.count(12, "%d song", "%d songs"), {})
        RowLine()
        NameRow(NameKind.Artist, "${Samples.LONG_ARTIST} e Convidados", words.count(1, "%d song", "%d songs"), {})
        RowLine()
        NameRow(NameKind.Folder, "Para cantar em dupla", words.count(8, "%d song", "%d songs"), {})
        RowLine()
        NameRow(NameKind.Folder, "Songs that everybody at the table knows by heart", "134 songs", {})
    }
}

@Composable
internal fun QueueRowSamples() {
    var asks by remember { mutableStateOf<QueueEntry?>(null) }

    @Composable
    fun row(entry: QueueEntry, isLast: Boolean = false, working: QueueStep? = null, refusal: String? = null) {
        QueueRow(
            entry, isLast, star = {},
            step = { if (it == QueueStep.Remove) asks = entry },
            working = working, refusal = refusal,
        )
        RowLine()
    }

    Column {
        row(QueueEntry("Paper Lanterns", 1, "The Tin Sparrows", "#1001", "Ana", isFavorite = true))
        row(QueueEntry("Rua Sem Fim", 2, "Banda Maré Alta", "#2044", "Leo"), working = QueueStep.Up)
        row(QueueEntry("Harbor", 3, "Copper Lake", "#12"), refusal = words("The device is offline."))
        row(
            QueueEntry(
                "${Samples.LONG_TITLE} (Ao Vivo)", 114, "${Samples.LONG_ARTIST} e Convidados", "#10388",
                "Celular da Maria Eduarda da Conceição",
            ),
            isLast = true,
        )
        // An app that may only look.
        QueueRow(QueueEntry("Glass Mountain", 5, "Copper Lake", "#88", "Ana"), isLast = true)

        val withdraw = RowAction(words("Withdraw"), R.drawable.ic_close, isDestructive = true)
        ListHead(words("My songs"))
        RequestRow("Paper Lanterns", words("in the queue, number %d", 2), artist = "The Tin Sparrows", actions = listOf(withdraw))
        RowLine()
        RequestRow("Harbor", words("waiting for the host"), artist = "Copper Lake", actions = listOf(withdraw))
        RowLine()
        RequestRow("Rua Sem Fim", words("sung"), artist = "Banda Maré Alta")
        ListHead(words("Waiting for you"))
        RequestRow(
            Samples.LONG_TITLE, "Ana", artist = Samples.LONG_ARTIST,
            actions = listOf(
                RowAction(words("Accept"), R.drawable.ic_check),
                RowAction(words("Accept and play next"), R.drawable.ic_up),
                RowAction(words("Decline"), R.drawable.ic_close, isDestructive = true),
            ),
        )
    }
    asks?.let { entry -> Confirm(words("Remove “%s” from the queue?", entry.title)) { asks = null } }
}

@Composable
internal fun FilterSamples() {
    var language by remember { mutableStateOf<String?>("pt") }
    var letter by remember { mutableStateOf<String?>(null) }
    val titles = listOf(words("Songs"), words("Artists"), words("Favorites"))
    var mode by remember { mutableIntStateOf(0) }
    var showsExtras by remember { mutableStateOf(false) }
    val languages = listOf(FilterOption("en", "English (5812)"), FilterOption("pt", "Português (4931)"))

    @Composable
    fun filters() {
        SegmentSwitch(titles.mapIndexed { index, title -> index to title }, mode, { mode = it }, starred = 2)
        PickerLines(
            fills = !isWide,
            switch = { ExtraSwitch(showsExtras, { showsExtras = it }) },
        ) {
            FilterMenu(words("All languages"), words("All languages"), languages, language, { language = it })
            LetterMenu(letter, { letter = it })
        }
        val chips = languages.filter { it.id == language } + letters.filter { it.id == letter }
        FilterChips(chips, { if (it.id == language) language = null else letter = null })
    }

    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        filters()
        InsideHead(words("All artists"), "Banda Maré Alta", {})
        // The same over the favorites.
        TopTheme(isFavorites = true) {
            Column(
                Modifier.background(palette.nowSoft, FieldShape).padding(16.dp),
                Arrangement.spacedBy(8.dp),
            ) {
                filters()
                InsideHead(
                    words("All folders"), "Songs that everybody at the table knows by heart", {},
                    actions = listOf(
                        RowAction(words("Sync this folder with another device"), R.drawable.ic_sync),
                        RowAction(words("Rename"), R.drawable.ic_pencil),
                    ),
                )
            }
        }
    }
}

@Composable
internal fun SearchSamples() {
    var text by remember { mutableStateOf("lantern") }
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        SearchField(text, words("Song title or number"), { text = it })
        SearchField("", words("Search artists"), {})
        CkField(
            "", {}, Modifier.fillMaxWidth(), words("Name on the karaoke machine"), "Ana",
            words("Shown beside the songs this app adds to the queue."),
        )
    }
}

private fun nextLevel(level: Int?, by: Int): Int? =
    Samples.levels.getOrNull(Samples.levels.indexOf(level) + by) ?: level

/** A card that answers, so that every control can be tried. */
@Composable
internal fun LiveNowCard(modifier: Modifier = Modifier) {
    var mixer by remember { mutableStateOf(Samples.mixer) }
    var isFavorite by remember { mutableStateOf(true) }
    NowCard(
        Player(Samples.playing, isFavorite = isFavorite, mixer = mixer),
        act = { action ->
            // A unit takes a moment, and sometimes longer.
            delay(if (action == PlayerAction.Skip) 2_000 else 100)
            mixer = when (action) {
                is PlayerAction.Key -> mixer.copy(key = mixer.key + action.by)
                PlayerAction.KeyReset -> mixer.copy(key = 0)
                is PlayerAction.Tempo -> mixer.copy(tempo = mixer.tempo + action.by)
                PlayerAction.TempoReset -> mixer.copy(tempo = 0)
                is PlayerAction.Song -> mixer.copy(song = nextLevel(mixer.song, action.by))
                is PlayerAction.Mic -> mixer.copy(mic = nextLevel(mixer.mic, action.by))
                is PlayerAction.Echo -> mixer.copy(echo = nextLevel(mixer.echo, action.by))
                else -> mixer
            }
        },
        modifier,
        star = { isFavorite = !isFavorite },
    )
}

@Composable
internal fun NowSamples() {
    Column(verticalArrangement = Arrangement.spacedBy(40.dp)) {
        LiveNowCard()
        // With a queue manager: no *Next*, and no sound controls.
        NowCard(Player(Samples.playingLong), {}, star = {})
    }
}

/** The card with nothing to play, and with no unit. */
@Composable
internal fun AwaySamples() {
    Column(verticalArrangement = Arrangement.spacedBy(40.dp)) {
        NowCard(Player(null, next = "Rua Sem Fim"), {})
        NowCard(Player(null, mixer = Samples.mixer), {}, refusal = words("The device is offline."))
    }
}

@Composable
internal fun PlayerBarSamples() {
    val none = WindowInsets()
    Column(Modifier.padding(vertical = 16.dp), Arrangement.spacedBy(24.dp)) {
        PlayerBar(Samples.playing, null, {}, none)
        PlayerBar(Samples.playingLong, null, {}, none)
        // On the Now screen, which shows the card already.
        PlayerBar(null, "Rua Sem Fim", null, none)
        PlayerAwayBar(Gap.Trying(words("Looking for a karaoke device on this network…")), none)
        PlayerAwayBar(Gap.Lost(words("Device disconnected — reconnecting")), none)
    }
}

@Composable
internal fun BannerSamples() {
    Column(Modifier.padding(vertical = 16.dp), Arrangement.spacedBy(14.dp)) {
        Banner(
            words("Demo: a simulated karaoke machine with invented songs"),
            actions = listOf(BannerAction(words("Leave the demo")) {}),
        )
        Banner(
            words("%s %s is out.", "CK Karaoke", "2.1.0"),
            actions = listOf(
                BannerAction(words("Download"), isMain = true) {},
                BannerAction(words("What's new")) {},
                BannerAction(words("Later")) {},
                BannerAction(words("Skip this version")) {},
            ),
        )
        val side = Modifier.padding(horizontal = 16.dp)
        NoticeSnackbar(Notice(words("Queued: %s", "Paper Lanterns"), Notice.Level.Good), side)
        NoticeSnackbar(Notice(words("Playing next: %s", Samples.LONG_TITLE), Notice.Level.Now), side)
        NoticeSnackbar(Notice(words("The device is offline."), Notice.Level.Alert), side)
        NoticeSnackbar(Notice(words("%s (not acknowledged)", "Paper Lanterns")), side)
        NoticeSnackbar(
            Notice(words("Device disconnected — reconnecting"), Notice.Level.Alert, words("Refresh")), side,
        )
    }
}

@Composable
internal fun StateSamples() {
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        EmptyState(R.drawable.ic_search, words("Nothing matches “%s”.", "lantern"))
        EmptyState(R.drawable.ic_star, words("This folder is empty. Star a song to file it here."))
        EmptyState(
            R.drawable.ic_queue,
            words("The queue is empty."),
            hint = words("Queue a song to start"),
            offer = Offer(words("Songs")) {},
        )
        LoadingState(words("Looking for a karaoke device on this network…"))
        LoadingState(words("Downloading the song list from the karaoke device…"), fraction = 0.42f)
        LoadingState(words("Downloading the song list from the queue manager…"))
    }
}

/** What the star opens, with folders that answer. */
@Composable
internal fun SampleFolders(
    song: Song,
    close: () -> Unit,
    start: List<Folder> = listOf(
        Folder(1, "Duets", false, 12),
        Folder(2, "Para cantar em dupla", true, 8),
        Folder(3, "Friday", false, 41),
    ),
    startsMany: Boolean = false,
    problem: String? = null,
) {
    var folders by remember { mutableStateOf(start) }
    var name by remember { mutableStateOf("") }
    var isMany by remember { mutableStateOf(startsMany) }
    FolderPicker(
        song.title,
        song.artist,
        folders,
        name,
        { name = it },
        toggle = { held ->
            folders = folders.map { if (it == held) it.copy(holds = !it.holds) else it }
            if (!isMany) close()
        },
        make = {
            if (name.isNotBlank()) folders += Folder(folders.size + 1L, name, false, 0)
            name = ""
        },
        more = { isMany = true },
        close = close,
        isMany = isMany,
        problem = problem,
    )
}

@Composable
internal fun FolderSamples() {
    Column(verticalArrangement = Arrangement.spacedBy(40.dp)) {
        SampleFolders(Samples.songs.first(), {})
        SampleFolders(
            Song(Samples.LONG_TITLE, Samples.LONG_ARTIST), {},
            listOf(Folder(4, "Songs that everybody at the table knows by heart", false, 1134)),
            startsMany = true,
            problem = words("A folder needs a name."),
        )
    }
}
