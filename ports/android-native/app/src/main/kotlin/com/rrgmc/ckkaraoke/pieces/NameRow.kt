package com.rrgmc.ckkaraoke.pieces

import androidx.compose.material3.ListItem
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.rrgmc.ckkaraoke.R
import com.rrgmc.ckkaraoke.theme.palette

enum class NameKind { Artist, Folder }

/** An artist or a favorites folder: a name, and how many songs it holds, such as `12 songs`. The whole row opens it. */
@Composable
fun NameRow(
    kind: NameKind,
    name: String,
    count: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    ListItem(
        onClick,
        modifier,
        leadingContent = if (kind == NameKind.Folder) {
            { Mark(R.drawable.ic_folder, size = 24.dp, tint = palette.nowMark) }
        } else {
            null
        },
        supportingContent = { Text(count, color = palette.textDim, style = MaterialTheme.typography.bodyMedium) },
        trailingContent = { Chevron(Point.End) },
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Text(name, style = MaterialTheme.typography.bodyLarge, fontWeight = FontWeight.SemiBold)
    }
}
