package com.rrgmc.ckkaraoke.pieces

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.add
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.unit.dp
import com.rrgmc.ckkaraoke.R
import com.rrgmc.ckkaraoke.theme.palette
import com.rrgmc.ckkaraoke.words.words

/** A folder that a song can go in. [holds] is whether the song is in it. */
data class Folder(val id: Long, val name: String, val holds: Boolean, val songs: Int)

/**
 * Which folders a song goes in: each folder with a star, and a box for the [name] of a new one.
 *
 * One tap files the song, and the same tap takes it out again. The list closes after it, unless somebody
 * asked for more folders, which is [isMany]. [problem] is why nothing was filed.
 */
@Composable
fun FolderPicker(
    title: String,
    artist: String?,
    folders: List<Folder>,
    name: String,
    onName: (String) -> Unit,
    toggle: (Folder) -> Unit,
    make: () -> Unit,
    more: () -> Unit,
    close: () -> Unit,
    modifier: Modifier = Modifier,
    isMany: Boolean = false,
    problem: String? = null,
) {
    Column(modifier.fillMaxWidth(), Arrangement.spacedBy(12.dp)) {
        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Column(Modifier.weight(1f).semantics(mergeDescendants = true) { heading() }) {
                Text(title, fontWeight = FontWeight.SemiBold, style = MaterialTheme.typography.titleMedium)
                artist?.let { Text(it, color = palette.textDim, style = MaterialTheme.typography.bodyMedium) }
            }
            RoundButton(words("Close"), R.drawable.ic_close, close)
        }
        if (problem != null) {
            Text(
                problem,
                Modifier.semantics { liveRegion = LiveRegionMode.Polite },
                color = palette.alert,
                style = MaterialTheme.typography.bodyMedium,
            )
        }
        Column {
            folders.forEach { folder ->
                FolderChoice(folder) { toggle(folder) }
                RowLine()
            }
        }
        val add = @Composable { CkButton(words("Add"), make) }
        if (largeText) {
            NewFolder(name, onName, make)
            add()
        } else {
            Row(
                horizontalArrangement = Arrangement.spacedBy(8.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                NewFolder(name, onName, make, Modifier.weight(1f))
                add()
            }
        }
        if (isMany) {
            CkButton(words("Done"), close, kind = ButtonKind.Main)
        } else {
            CkButton(words("Add to more than one…"), more, kind = ButtonKind.Plain)
        }
    }
}

@Composable
private fun FolderChoice(folder: Folder, toggle: () -> Unit) {
    Row(
        Modifier
            .fillMaxWidth()
            .toggleable(folder.holds, role = Role.Checkbox) { toggle() }
            .heightIn(min = TouchTarget)
            .padding(vertical = 8.dp),
        horizontalArrangement = Arrangement.spacedBy(12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Mark(
            if (folder.holds) R.drawable.ic_star_on else R.drawable.ic_star,
            size = 24.dp,
            tint = if (folder.holds) palette.nowMark else palette.textDim,
        )
        Text(
            folder.name,
            Modifier.weight(1f),
            fontWeight = if (folder.holds) FontWeight.SemiBold else null,
            style = MaterialTheme.typography.bodyLarge,
        )
        Text(folder.songs.toString(), color = palette.textDim, style = MaterialTheme.typography.bodyMedium)
    }
}

@Composable
private fun NewFolder(name: String, onName: (String) -> Unit, make: () -> Unit, modifier: Modifier = Modifier) {
    val label = words("New folder name")
    CkField(
        name,
        onName,
        modifier.fillMaxWidth().semantics { contentDescription = label },
        placeholder = words("New folder…"),
        keyboardOptions = KeyboardOptions(KeyboardCapitalization.Words, imeAction = ImeAction.Done),
        keyboardActions = KeyboardActions { make() },
    )
}
