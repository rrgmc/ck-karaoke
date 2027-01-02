import SwiftUI

/// The words of the app in one language, as the Go core hands them over.
///
/// **The key is the English text**, as in the package `i18n`: `words("Add to queue")`. A key that the table does
/// not have is shown as it is, so English needs no table and nothing is ever blank.
struct Words: Sendable, Equatable {
    private let table: [String: String]

    init(_ table: [String: String] = [:]) { self.table = table }

    func callAsFunction(_ key: String) -> String { table[key] ?? key }

    /// Puts values into a text, as `words("Removed from %s", folder)`.
    func callAsFunction(_ key: String, _ values: any CustomStringConvertible...) -> String {
        Self.fill(self(key), values.map(\.description))
    }

    /// Chooses by a count, which is also the first value: `words.count(3, "%d song", "%d songs")`. English and
    /// Portuguese have the same rule.
    func count(
        _ count: Int, _ one: String, _ other: String, _ values: any CustomStringConvertible...
    ) -> String {
        Self.fill(self(count == 1 ? one : other), ["\(count)"] + values.map(\.description))
    }

    /// Go's `%s` and `%d`, and `%[2]d` for a value out of its order. Anything else stays as it is.
    private static func fill(_ text: String, _ values: [String]) -> String {
        var filled = ""
        var rest = text[...]
        var next = 0
        while let sign = rest.firstIndex(of: "%") {
            filled += rest[..<sign]
            rest = rest[rest.index(after: sign)...]
            if rest.first == "%" {
                filled += "%"
                rest.removeFirst()
                continue
            }
            var verb = rest
            if verb.first == "[", let end = verb.firstIndex(of: "]"),
                let place = Int(verb[verb.index(after: verb.startIndex)..<end])
            {
                next = place - 1
                verb = verb[verb.index(after: end)...]
            }
            guard let kind = verb.first, kind == "s" || kind == "d", values.indices.contains(next) else {
                filled += "%"
                continue
            }
            filled += values[next]
            next += 1
            rest = verb.dropFirst()
        }
        return filled + rest
    }
}

extension EnvironmentValues {
    /// The words of the app, for the pieces whose words are always the same. **A row of a list does not read
    /// this**: it gets its words from the list, which reads them once.
    @Entry var words = Words()
}
