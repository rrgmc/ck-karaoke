import SwiftUI

/// A list with nothing in it: why, and what to do about it.
struct EmptyState: View {
    struct Offer {
        let title: String
        let perform: () -> Void
    }

    let icon: ImageResource
    let message: String
    var hint: String?
    var offer: Offer?
    var tint = Color(.textDim)

    var body: some View {
        VStack(spacing: 12) {
            Mark(icon, size: 40).foregroundStyle(tint)
            Text(verbatim: message).font(.body).foregroundStyle(Color(.text))
            if let hint {
                Text(verbatim: hint).font(.label).foregroundStyle(Color(.textDim))
            }
            if let offer {
                Button(action: offer.perform) { Text(verbatim: offer.title) }
                    .buttonStyle(.remote(.main, .field))
            }
        }
        .multilineTextAlignment(.center)
        // Every word, in a container that would rather shorten one.
        .fixedSize(horizontal: false, vertical: true)
        .frame(maxWidth: 420)
        .padding(.vertical, 32)
        .frame(maxWidth: .infinity)
    }
}

/// Something that takes a moment. With a `fraction` it is a bar, as for the download of the song list.
struct LoadingState: View {
    let message: String
    /// From 0 to 1, or none while nobody knows. A queue manager does not say how long its song list is.
    var fraction: Double?

    var body: some View {
        VStack(spacing: 12) {
            if let fraction {
                ProgressView(value: min(max(fraction, 0), 1))
                    .progressViewStyle(.linear)
                    .tint(Color(.action))
                    .frame(maxWidth: 280)
                Text(verbatim: min(max(fraction, 0), 1).formatted(.percent.precision(.fractionLength(0))))
                    .font(.label.weight(.semibold).monospacedDigit())
                    .foregroundStyle(Color(.text))
            } else {
                ProgressView().controlSize(.large)
            }
            Text(verbatim: message)
                .font(.label)
                .foregroundStyle(Color(.textDim))
                .multilineTextAlignment(.center)
                .fixedSize(horizontal: false, vertical: true)
        }
        .padding(.vertical, 32)
        .frame(maxWidth: .infinity)
        .accessibilityElement(children: .combine)
    }
}

#if DEBUG
struct StateSamples: View {
    var body: some View {
        VStack(spacing: 8) {
            EmptyState(icon: .search, message: "Nothing matches “lantern”.")
            EmptyState(icon: .star, message: "Esta pasta está vazia. Marque uma música com a estrela para guardá-la aqui.")
            EmptyState(
                icon: .alert, message: "The queue manager is not answering.", tint: Color(.alert))
            EmptyState(
                icon: .note, message: "No karaoke machine here?",
                hint: "Look around with a simulated one and invented songs.",
                offer: .init(title: "Try the demo", perform: {}))
            LoadingState(message: "Procurando um aparelho de karaokê nesta rede…")
            LoadingState(message: "Downloading the song list from the karaoke device…", fraction: 0.4)
        }
    }
}

#Preview("Light") { StateSamples().sample(.light) }
#Preview("Dark") { StateSamples().sample(.dark) }
#Preview("Largest text") { StateSamples().sample(.largest) }
#endif
