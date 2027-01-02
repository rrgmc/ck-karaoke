import SwiftUI

/// One choice of a filter.
struct FilterOption: Identifiable, Equatable {
    let id: String
    /// Such as `English (58)`.
    let title: String
}

/// A filter with one choice at a time: the language, or the first letter. It shows what is chosen, and has the
/// accent while it narrows the list.
struct FilterMenu: View {
    /// What the filter is about, for VoiceOver.
    let name: String
    /// What it shows with nothing chosen, such as *All languages*. It is also the way back to that.
    let all: String
    let options: [FilterOption]
    @Binding var choice: String?

    var body: some View {
        Menu {
            Picker(name, selection: $choice) {
                Text(verbatim: all).tag(String?.none)
                ForEach(options) { Text(verbatim: $0.title).tag(String?.some($0.id)) }
            }
            .pickerStyle(.inline)
            .labelsHidden()
        } label: {
            FilterLabel(text: shown, isOn: choice != nil)
        }
        .filterMenuStyle(isOn: choice != nil)
        .accessibilityLabel(name)
        .accessibilityValue(shown)
    }

    private var shown: String {
        options.first { $0.id == choice }?.title ?? all
    }
}

extension FilterMenu {
    /// The first letter. With nothing chosen it says *A–Z*, which names it in four characters. The unit files
    /// every title that begins with a digit together, as `0`.
    static func letters(_ words: Words, choice: Binding<String?>) -> FilterMenu {
        FilterMenu(
            name: words("Filter by first letter"), all: "A–Z", options: letters, choice: choice)
    }

    private static let letters =
        "ABCDEFGHIJKLMNOPQRSTUVWXYZ".map { FilterOption(id: String($0), title: String($0)) }
        + [FilterOption(id: "0", title: "0–9")]
}

private struct FilterLabel: View {
    let text: String
    let isOn: Bool

    var body: some View {
        HStack(spacing: 6) {
            Text(verbatim: text)
                .foregroundStyle(Color(isOn ? .actionText : .text))
                .multilineTextAlignment(.leading)
            Mark(.folded, size: 14)
        }
    }
}

extension View {
    fileprivate func filterMenuStyle(isOn: Bool) -> some View {
        menuStyle(.button)
            .menuIndicator(.hidden)
            .buttonStyle(.remote(isOn ? .soft : .plain, .field))
    }
}

/// What narrows the list now, each with its way out. With nothing, nothing is drawn.
struct FilterChips: View {
    /// What is on, such as `Starts with S`.
    let filters: [FilterOption]
    /// Such as *Remove*, for VoiceOver.
    let removeLabel: String
    let remove: (String) -> Void

    var body: some View {
        if !filters.isEmpty {
            FlowLayout {
                ForEach(filters) { filter in
                    // The whole chip is the button. Its ✕ alone would be too small to touch.
                    Button { remove(filter.id) } label: { FilterChip(text: filter.title) }
                        .buttonStyle(.plain)
                        .accessibilityLabel("\(removeLabel), \(filter.title)")
                }
            }
        }
    }
}

private struct FilterChip: View {
    let text: String

    var body: some View {
        HStack(spacing: 6) {
            Text(verbatim: text)
            Mark(.close, size: 12)
        }
        .font(.detail.weight(.medium))
        .foregroundStyle(Color(.actionText))
        .padding(.horizontal, 12)
        .padding(.vertical, 6)
        // Not a capsule, whose ends would cut into words that take two lines.
        .background(Color(.actionSoft), in: .rect(cornerRadius: 16))
        .overlay(RoundedRectangle(cornerRadius: 16).strokeBorder(Color(.action)))
        .pointed(in: .rect(cornerRadius: 16))
        .frame(minHeight: touchTarget)
        .contentShape(.rect)
    }
}

/// One choice of a few, all of them in sight: songs, artists and favorites. It is the system's segmented control,
/// whose words do not grow with the text, so the largest sizes have a menu in its place.
struct SegmentedSwitch<Value: Hashable>: View {
    /// What the choice is about, for VoiceOver.
    let name: String
    let choices: [(value: Value, title: String)]
    @Binding var choice: Value

    @Environment(\.dynamicTypeSize) private var textSize

    var body: some View {
        if textSize.isAccessibilitySize {
            Menu { picker.pickerStyle(.inline) } label: {
                FilterLabel(text: choices.first { $0.value == choice }?.title ?? "", isOn: true)
            }
            .filterMenuStyle(isOn: true)
            .accessibilityLabel(name)
        } else {
            picker.pickerStyle(.segmented)
        }
    }

    private var picker: some View {
        Picker(name, selection: $choice) {
            ForEach(choices, id: \.value) { Text(verbatim: $0.title).tag($0.value) }
        }
        .labelsHidden()
    }
}

extension View {
    /// The system's search field over a list. On a phone it is always in sight, because finding a song is what
    /// the list is for.
    func songSearch(_ text: Binding<String>, prompt: String) -> some View {
        #if os(iOS)
        searchable(text: text, placement: .navigationBarDrawer(displayMode: .always), prompt: Text(verbatim: prompt))
            .autocorrectionDisabled()
            .textInputAutocapitalization(.never)
        #else
        searchable(text: text, prompt: Text(verbatim: prompt)).autocorrectionDisabled()
        #endif
    }
}

#if DEBUG
struct FilterSamples: View {
    @State private var list = "songs"
    @State private var language: String? = "3"
    @State private var letter: String?

    private let words = Samples.portuguese
    private static let languages = [
        FilterOption(id: "0", title: "English (58)"), FilterOption(id: "3", title: "Português (31)"),
    ]

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            SegmentedSwitch(
                name: "List",
                choices: [
                    ("songs", words("Songs")), ("artists", words("Artists")), ("favorites", words("Favorites")),
                ], choice: $list)
            FlowLayout {
                FilterMenu(
                    name: "Language", all: words("All languages"), options: Self.languages, choice: $language)
                FilterMenu.letters(words, choice: $letter)
                FilterMenu(
                    name: "Language", all: words("All languages"), options: Self.languages, choice: .constant(nil))
                FilterMenu.letters(words, choice: .constant("S"))
            }
            FilterChips(
                filters: Self.languages.filter { $0.id == language }
                    + [.init(id: "text", title: "música para cantar com a família inteira")],
                removeLabel: "Remove", remove: { _ in language = nil })
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}

#Preview("Light") { FilterSamples().sample(.light) }
#Preview("Dark") { FilterSamples().sample(.dark) }
#Preview("Largest text") { FilterSamples().sample(.largest) }
#endif
