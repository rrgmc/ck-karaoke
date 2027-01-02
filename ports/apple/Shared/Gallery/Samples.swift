#if DEBUG
import SwiftUI

/// The three looks that every piece is checked in.
enum SampleLook: String, CaseIterable, Identifiable {
    case light, dark, largest

    var id: Self { self }

    var colorScheme: ColorScheme { self == .dark ? .dark : .light }
    var textSize: DynamicTypeSize { self == .largest ? .accessibility5 : .large }
}

extension View {
    /// A piece's samples in one look, on the app's ground.
    func sample(_ look: SampleLook) -> some View {
        ScrollView { padding(16) }
            .background(Color(.screen))
            .environment(\.dynamicTypeSize, look.textSize)
            .preferredColorScheme(look.colorScheme)
    }
}

/// What the samples are made of. Every song and singer is invented.
@MainActor enum Samples {
    /// A part of the Portuguese table. **The app's own words come from the Go core**, which has all of them in the
    /// package `i18n`, with these keys.
    static let portuguese = Words([
        "Songs": "Músicas", "Artists": "Artistas", "Favorites": "Favoritos", "Now": "Tocando", "Queue": "Fila",
        "Now Playing": "Tocando agora", "Settings": "Ajustes", "Pause": "Pausar", "Next": "Próxima",
        "Skip": "Pular", "Stop": "Parar", "Repeat": "Repetir", "Key": "Tom", "Tempo": "Andamento",
        "Song": "Música", "Mic": "Microfone", "Echo": "Eco", "Melody": "Melodia", "Toggle": "Alternar",
        "reset": "zerar", "All languages": "Todos os idiomas",
        "Filter by first letter": "Filtrar pela primeira letra", "%d song": "%d música", "%d songs": "%d músicas",
        "Add": "Adicionar", "Close": "Fechar", "Done": "Pronto", "New folder name": "Nome da nova pasta",
        "New folder…": "Nova pasta…", "Add to more than one…": "Adicionar a mais de uma…",
    ])

    static let songExtras = [
        RowAction(id: "next", title: "Play next", icon: .up),
        RowAction(id: "play", title: "Play now", icon: .play),
    ]

    static let songRemoval = RowAction(
        id: "remove", title: "Remove from this folder", icon: .close, kind: .destructive)

    static func queueActions(isFirst: Bool = false, isLast: Bool = false) -> [RowAction] {
        [
            RowAction(id: "up", title: "Move up", icon: .up, isEnabled: !isFirst),
            RowAction(id: "down", title: "Move down", icon: .down, isEnabled: !isLast),
            RowAction(id: "remove", title: "Remove from queue", icon: .close, kind: .destructive),
        ]
    }

    static let hostActions = [
        RowAction(id: "accept", title: "Accept", icon: .check, kind: .main),
        RowAction(id: "accept-next", title: "Accept and play next", icon: .up),
        RowAction(id: "decline", title: "Decline", icon: .close, kind: .destructive),
    ]

    static func star(isOn: Bool, press: @escaping () -> Void = {}) -> StarButton {
        StarButton(
            isOn: isOn, labels: .init(favorite: "Add to favorites", favorited: "In your favorites"), press: press)
    }
}
#endif
