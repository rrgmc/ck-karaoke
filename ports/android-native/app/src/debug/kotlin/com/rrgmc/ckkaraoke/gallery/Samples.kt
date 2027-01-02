package com.rrgmc.ckkaraoke.gallery

import androidx.compose.runtime.getValue
import com.rrgmc.ckkaraoke.pieces.Mixer
import com.rrgmc.ckkaraoke.pieces.NowPlaying
import com.rrgmc.ckkaraoke.pieces.Song
import com.rrgmc.ckkaraoke.words.Words

/** Invented songs, and the words that the pieces and the samples read in Portuguese. */
internal object Samples {
    /**
     * The part of `i18n/pt_br.go` that the gallery needs. The app has the whole table from the Go core. `WordsTest`
     * compares this one with the file.
     */
    val portuguese = Words(
        mapOf(
            "Songs" to "Músicas",
            "Now" to "Tocando",
            "Queue" to "Fila",
            "Settings" to "Ajustes",
            "Now Playing" to "Tocando agora",
            "Artists" to "Artistas",
            "Favorites" to "Favoritos",
            "Cancel" to "Cancelar",
            "Nothing playing" to "Nada tocando",
            "Up next: %s" to "A seguir: %s",
            "Queue a song to start" to "Coloque uma música na fila para começar",
            "Pause" to "Pausar",
            "Next" to "Próxima",
            "Skip" to "Pular",
            "Stop" to "Parar",
            "Repeat" to "Repetir",
            "Key" to "Tom",
            "Tempo" to "Andamento",
            "Song" to "Música",
            "Mic" to "Microfone",
            "Echo" to "Eco",
            "Melody" to "Melodia",
            "Toggle" to "Alternar",
            "reset" to "zerar",
            "Refresh" to "Atualizar",
            "Remove from queue" to "Tirar da fila",
            "Remove “%s” from the queue?" to "Tirar “%s” da fila?",
            "The queue is empty." to "A fila está vazia.",
            "Clear search" to "Limpar a pesquisa",
            "All languages" to "Todos os idiomas",
            "Filter by first letter" to "Filtrar pela primeira letra",
            "Show play-now controls" to "Mostrar os botões de tocar agora",
            "New folder name" to "Nome da nova pasta",
            "Sync this folder with another device" to "Sincronizar esta pasta com outro aparelho",
            "Add" to "Adicionar",
            "All artists" to "Todos os artistas",
            "All folders" to "Todas as pastas",
            "Rename" to "Renomear",
            "Search artists" to "Pesquisar artistas",
            "Search folders" to "Pesquisar pastas",
            "Song title or number" to "Título ou número da música",
            "%d song" to "%d música",
            "%d songs" to "%d músicas",
            "%d artists" to "%d artistas",
            "%d folders" to "%d pastas",
            "Nothing matches “%s”." to "Nada corresponde a “%s”.",
            "No songs here." to "Nenhuma música aqui.",
            "This folder is empty. Star a song to file it here." to
                "Esta pasta está vazia. Marque uma música com a estrela para guardá-la aqui.",
            "Find it on YouTube" to "Procurar no YouTube",
            "Add to queue" to "Adicionar à fila",
            "Play next" to "Tocar em seguida",
            "Play now" to "Tocar agora",
            "Remove from this folder" to "Tirar desta pasta",
            "Try the demo" to "Experimentar a demonstração",
            "Leave the demo" to "Sair da demonstração",
            "Demo: a simulated karaoke machine with invented songs" to
                "Demonstração: aparelho simulado, músicas inventadas",
            "queued" to "na fila",
            "next up" to "a seguir",
            "playing" to "tocando",
            "done" to "feito",
            "sent" to "enviado",
            "Queued: %s" to "Na fila: %s",
            "Playing next: %s" to "Toca em seguida: %s",
            "%s (not acknowledged)" to "%s (sem confirmação)",
            "In your favorites" to "Nos seus favoritos",
            "Add to favorites" to "Adicionar aos favoritos",
            "Choose a folder" to "Escolha uma pasta",
            "New folder…" to "Nova pasta…",
            "Done" to "Pronto",
            "Add to more than one…" to "Adicionar a mais de uma…",
            "Close" to "Fechar",
            "The device is offline." to "O aparelho está desconectado.",
            "Device disconnected — reconnecting" to "Aparelho desconectado — reconectando",
            "Looking for a karaoke device on this network…" to "Procurando um aparelho de karaokê nesta rede…",
            "Downloading the song list from the karaoke device…" to
                "Baixando a lista de músicas do aparelho de karaokê…",
            "Downloading the song list from the queue manager…" to
                "Baixando a lista de músicas do gerenciador de fila…",
            "My songs" to "Minhas músicas",
            "in the queue, number %d" to "na fila, número %d",
            "waiting for the host" to "esperando quem organiza",
            "sung" to "cantada",
            "Withdraw" to "Desistir",
            "Waiting for you" to "Esperando por você",
            "Accept" to "Aceitar",
            "Accept and play next" to "Aceitar e tocar em seguida",
            "Decline" to "Recusar",
            "Move up" to "Subir",
            "Move down" to "Descer",
            "Remove" to "Remover",
            "A folder needs a name." to "A pasta precisa de um nome.",
            "%s %s is out." to "Saiu o %s %s.",
            "Download" to "Baixar",
            "What's new" to "Novidades",
            "Later" to "Depois",
            "Skip this version" to "Pular esta versão",
            "Karaoke machine" to "Aparelho de karaokê",
            "Name on the karaoke machine" to "Nome no aparelho de karaokê",
            "Shown beside the songs this app adds to the queue." to
                "Aparece ao lado das músicas que este aplicativo põe na fila.",
        ),
    )

    const val LONG_TITLE = "Quando a Chuva Voltar Pela Janela da Cozinha e Molhar Todas as Partituras"
    const val LONG_ARTIST = "Orquestra Popular dos Amigos do Bairro de Cima"

    val playing = NowPlaying(
        "Paper Lanterns", "The Tin Sparrows", "#1001", "1:12",
        listOf("Paper lanterns over the bay", "one for every word I did not say"),
    )
    val playingLong = NowPlaying(
        LONG_TITLE, LONG_ARTIST, "#10388", "12:07",
        listOf("E quando a chuva voltar pela janela da cozinha, meu amor, guarde as partituras na gaveta de cima"),
    )

    /** The thirteen levels of a unit. */
    val levels = listOf(0, 8, 16, 25, 33, 41, 50, 58, 66, 75, 83, 91, 100)

    /** In the middle, all the way up, and not known. */
    val mixer = Mixer(key = -2, tempo = 0, song = 75, mic = 100, echo = null, steps = -6..6)

    /** One for each first letter, and a few more, in the order of a list. */
    val songs: List<Song> = run {
        val first = listOf(
            "Amber", "Broken", "Copper", "Distant", "Evening", "Falling", "Golden", "Hidden", "Ivory", "July", "Kitchen",
            "Little", "Midnight", "Northern", "Open", "Paper", "Quiet", "Restless", "Silver", "Thirteen", "Umbrella",
            "Velvet", "Winter", "Xadrez", "Yellow", "Zigzag",
        )
        val second = listOf("Bicycle", "Harbor", "Lanterns", "Orchard", "River", "Staircase", "Telephone", "Window")
        val artists = listOf("The Tin Sparrows", "Banda Maré Alta", "Copper Lake", LONG_ARTIST)
        first.flatMap { one -> second.map { "$one $it" } }.mapIndexed { index, title ->
            Song(title, artists[index % artists.size], "#${1001 + index * 7}", isFavorite = index % 5 == 0)
        }
    }
}
