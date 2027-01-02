import CKCore
import SwiftUI

/// The song that plays with its lyrics, the transport, and the machine's mixer.
struct NowScreen: View {
    @Environment(AppModel.self) private var app
    @Environment(\.hasSidebar) private var hasSidebar

    var body: some View {
        NavigationStack {
            VStack(spacing: 0) {
                // A wide window says it in the place of its player bar.
                if let gap = app.gap, !hasSidebar { PlayerAwayBar(gap: gap) }
                ScrollView {
                    PlayerCard(
                        now: playing, mixer: app.control.mixer, isAway: app.gap != nil, act: app.press
                    )
                    .frame(maxWidth: 560)
                    .padding(16)
                    .frame(maxWidth: .infinity)
                }
                .accessibilityIdentifier("player")
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Color(.screen))
            .navigationTitle(Text(verbatim: AppScreen.now.title(app.words)))
            .phoneTitle(isLarge: false)
        }
    }

    /// Nobody can put a song on a queue that is away, so nothing asks for one.
    private var playing: NowPlaying {
        var playing = app.control.playing(app.words)
        if app.gap != nil, !app.control.now.hasSong { playing.hint = nil }
        return playing
    }
}

extension AppModel {
    /// Does what a control of the player asks for, and answers whether it went well. The new state comes with the
    /// next update, so a slower one never puts an old value back.
    func press(_ action: PlayerAction) async -> Bool {
        func control(_ action: Control) async -> Bool {
            await ask { try await $0.control(action: action) } != nil
        }
        func step(_ control: Mixer, up: Bool) async -> Bool {
            // Only the microphone's volume uses the number. The unit has two, and today's app moves the first.
            await ask { try await $0.nudge(control: control, direction: up ? 1 : -1, mic: control == .mic ? 1 : 0) } != nil
        }
        return switch action {
        case .pause: await control(.pause)
        case .next: await control(.next)
        case .skip: await control(.skip)
        case .stop: await control(.stop)
        case .repeat: await control(.repeat)
        case .melody: await control(.melody)
        case .resetKey: await control(.resetKey)
        case .resetTempo: await control(.resetTempo)
        case .key(let up): await step(.key, up: up)
        case .tempo(let up): await step(.tempo, up: up)
        case .level(.song, let up): await step(.volume, up: up)
        case .level(.mic, let up): await step(.mic, up: up)
        case .level(.echo, let up): await step(.reverb, up: up)
        }
    }
}
