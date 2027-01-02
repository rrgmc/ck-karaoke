import SwiftUI

/// One thing that a row offers, as a button on it.
///
/// What this app may not do is no action at all, and is not drawn. `unavailable` is for one that is refused now,
/// and says why.
struct RowAction: Identifiable {
    /// What a row's state names it by, such as `next`.
    let id: String
    let title: String
    let icon: ImageResource
    var kind = ButtonKind.soft
    /// False for an action that can do nothing here, where the row itself shows why: the first song cannot move
    /// up.
    var isEnabled = true
    var unavailable: String?
    var perform: () -> Void = {}
}

/// Where the last press on a row stands.
enum RowState: Equatable {
    case idle
    /// The unit has not answered yet to the action with this ID.
    case working(String)
    /// The answer, in the place of the row's actions.
    case answered(RowBadge.Answer)

    fileprivate func phase(of action: RowAction) -> PressPhase { self == .working(action.id) ? .working : .idle }
}

/// The actions of a row, or the answer to the last press on one.
struct RowActions: View {
    let actions: [RowAction]
    let state: RowState
    /// The name of the row for VoiceOver, where every row has the same actions.
    var subject: String?

    var body: some View {
        if case .answered(let answer) = state {
            RowBadge(answer: answer).padding(.leading, 4)
        } else {
            ForEach(actions) { action in
                ActionButton(
                    action: action, phase: state.phase(of: action),
                    spoken: subject.map { "\(action.title), \($0)" })
            }
            // One press at a time: the answer takes the place of all of them.
            .allowsHitTesting(state == .idle)
        }
    }
}

/// The star of a song, which opens its folders.
struct StarButton: View {
    struct Labels {
        let favorite: String
        /// For a song that is in a folder.
        let favorited: String
    }

    let isOn: Bool
    let labels: Labels
    /// What the star opened, beside it on a wide screen.
    var filing: RowPopover?
    let press: () -> Void

    var body: some View {
        IconButton(
            label: isOn ? labels.favorited : labels.favorite, icon: isOn ? .starOn : .star,
            kind: isOn ? .now : .plain, action: press
        )
        .accessibilityAddTraits(isOn ? .isSelected : [])
        .background {
            if let filing { Color.clear.popover(isPresented: filing.isOpen) { filing.content() } }
        }
    }
}

/// What one of a row's buttons opens: a popover on a wide screen, and a sheet on a phone. **Only the row whose
/// button was pressed gets one**: each row pays for a popover while it scrolls in, although nobody opens it.
struct RowPopover {
    let isOpen: Binding<Bool>
    let content: () -> AnyView
}

/// The second line of a row: what the row says as the first view, and its buttons after it, at the end of the
/// line. Unless they stand `isTogether`, the buttons have a line of their own in a narrow row, and as many
/// lines as they need.
struct DetailsAndButtons: Layout {
    var isTogether = true
    /// With the largest text everything begins at the leading edge.
    var isLeading = false
    /// How far the first or the last circle goes over the edge, so that it is the circle that stands under the
    /// words, and not the area around it.
    var overhang: CGFloat = 4

    /// The narrowest row that has many buttons beside the words.
    private static let roomForAll: CGFloat = 480
    private static let gap: CGFloat = 8

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let width = proposal.replacingUnspecifiedDimensions(by: CGSize(width: Self.roomForAll, height: 0)).width
        return CGSize(width: width, height: arrange(subviews, width: width).height)
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        for (subview, place) in zip(subviews, arrange(subviews, width: bounds.width).places) {
            subview.place(
                at: CGPoint(x: bounds.minX + place.minX, y: bounds.minY + place.minY),
                proposal: ProposedViewSize(place.size))
        }
    }

    private func arrange(_ subviews: Subviews, width: CGFloat) -> (places: [CGRect], height: CGFloat) {
        guard let details = subviews.first else { return ([], 0) }
        let buttons = subviews.dropFirst().map { button in
            let size = button.sizeThatFits(.unspecified)
            // An answer in the largest text takes two lines.
            return size.width <= width ? size : button.sizeThatFits(.init(width: width, height: nil))
        }
        let all = buttons.map(\.width).reduce(0, +)
        if isTogether || width >= Self.roomForAll {
            let said = details.sizeThatFits(.init(width: max(width + overhang - all - Self.gap, 0), height: nil))
            let height = max(said.height, buttons.map(\.height).max() ?? 0)
            var places = [CGRect(origin: CGPoint(x: 0, y: (height - said.height) / 2), size: said)]
            var x = width + overhang - all
            for size in buttons {
                places.append(CGRect(origin: CGPoint(x: x, y: (height - size.height) / 2), size: size))
                x += size.width
            }
            return (places, height)
        }
        let said = details.sizeThatFits(.init(width: width, height: nil))
        var places = [CGRect(origin: .zero, size: said)]
        var y = said.height
        var line = 0..<0
        while line.upperBound < buttons.count {
            // One at least, or a very narrow row would never end.
            var end = line.upperBound + 1
            var used = buttons[end - 1].width
            while end < buttons.count, used + buttons[end].width <= width + 2 * overhang {
                used += buttons[end].width
                end += 1
            }
            line = line.upperBound..<end
            let height = buttons[line].map(\.height).max() ?? 0
            var x = isLeading ? -overhang : width + overhang - used
            for size in buttons[line] {
                places.append(CGRect(origin: CGPoint(x: x, y: y + (height - size.height) / 2), size: size))
                x += size.width
            }
            y += height
        }
        return (places, y)
    }
}

/// The answer to a press, in the place of the row's buttons.
struct RowBadge: View {
    struct Answer: Equatable {
        enum Level { case plain, good, now, alert }

        let text: String
        var level = Level.good
    }

    /// How long it stays before the buttons come back. Whoever shows it takes it away.
    static let duration = Duration.seconds(3)

    let answer: Answer

    var body: some View {
        Text(verbatim: answer.text)
            .font(.detail.weight(.semibold))
            .foregroundStyle(ink)
            .padding(.horizontal, 12)
            .padding(.vertical, 6)
            .background(ground, in: .rect(cornerRadius: 16))
            // As high as the buttons, so the list does not move under a finger.
            .frame(minHeight: touchTarget)
            .onAppear { AccessibilityNotification.Announcement(answer.text).post() }
    }

    private var ink: Color {
        switch answer.level {
        case .plain: Color(.textDim)
        case .good: Color(.good)
        case .now: Color(.now)
        case .alert: Color(.alert)
        }
    }

    private var ground: Color {
        switch answer.level {
        case .plain: Color(.surface)
        case .good: Color(.goodSoft)
        case .now: Color(.nowSoft)
        case .alert: Color(.alertSoft)
        }
    }
}
