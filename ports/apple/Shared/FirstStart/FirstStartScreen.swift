import CKCore
import SwiftUI
import UniformTypeIdentifiers

/// What the app shows until this device has a song list: how the search for a karaoke machine goes, and the other
/// ways to a list. The app's tabs would have nothing to show.
struct FirstStartScreen: View {
    @Environment(AppModel.self) private var app

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 16) {
                Text(verbatim: app.words("No song list yet"))
                    .font(.largeTitle.bold())
                    .foregroundStyle(Color(.text))
                    .fixedSize(horizontal: false, vertical: true)
                    .accessibilityAddTraits(.isHeader)
                if let list = app.songList {
                    Progress(list: list)
                    if !list.downloading {
                        Paragraph(list.text)
                        AddressCard()
                        if list.canImport { ImportCard() }
                        if app.app.offersDemo { DemoCard() }
                    }
                }
            }
            .padding(16)
            .frame(maxWidth: 560)
            .frame(maxWidth: .infinity)
        }
        .scrollDismissesKeyboard(.interactively)
        .background(Color(.screen))
        .accessibilityIdentifier("first-start")
    }
}

/// How it goes now: the permission, the search, the connection and the download. One of them at a time.
private struct Progress: View {
    let list: SongList

    @Environment(AppModel.self) private var app
    @Environment(\.openURL) private var openURL

    var body: some View {
        Group {
            if list.downloading {
                LoadingState(message: list.text, fraction: list.total > 0 ? Double(list.percent) / 100 : nil)
            } else if app.isNetworkDenied {
                EmptyState(
                    icon: .alert, message: app.words("This app is not allowed to use the local network."),
                    hint: app.words(
                        "Nothing can be found or reached without it. Turn on Local Network for this app in the settings."),
                    offer: .init(title: app.words("Open Settings")) { openURL(LocalNetwork.settings) },
                    tint: Color(.alert))
            } else if let problem = list.problem, app.connection.online {
                EmptyState(
                    icon: .alert, message: problem.said,
                    offer: .init(title: app.words("Try again")) {
                        Task { await app.ask { try await $0.downloadSongs() } }
                    }, tint: Color(.alert))
            } else if case .lost(let reason, _) = app.gap {
                EmptyState(icon: .alert, message: reason, tint: Color(.alert))
            } else {
                // The download begins by itself a moment after the connection.
                LoadingState(message: app.connection.online ? app.connection.hint : app.connection.said)
            }
        }
        .padding(.horizontal, 16)
        .background(Color(.surface), in: .rect(cornerRadius: 16))
        .accessibilityElement(children: .contain)
        .accessibilityIdentifier("first-start-state")
    }
}

/// An address typed by hand, and the way back to the search.
private struct AddressCard: View {
    @Environment(AppModel.self) private var app
    @State private var address = ""
    @State private var problem: String?
    @State private var isBusy = false
    @FocusState private var isTyping: Bool

    var body: some View {
        Card {
            Paragraph(app.words("Know its address? Type it here."))
            FlowLayout {
                TextField(app.words("Address"), text: $address)
                    .textFieldStyle(.plain)
                    .autocorrectionDisabled()
                    #if os(iOS)
                    .textInputAutocapitalization(.never)
                    .keyboardType(.URL)
                    .submitLabel(.go)
                    #endif
                    .focused($isTyping)
                    .onSubmit { connect(to: address) }
                    .padding(.horizontal, 12)
                    .padding(.vertical, 8)
                    .frame(minHeight: touchTarget)
                    .background(Color(.screen), in: .rect(cornerRadius: 12))
                    .overlay(RoundedRectangle(cornerRadius: 12).strokeBorder(Color(problem == nil ? .divider : .alert)))
                    .frame(minWidth: 200, maxWidth: 320)
                    .accessibilityIdentifier("address")
                Button { connect(to: address) } label: { Text(verbatim: app.words("Connect")) }
                    .buttonStyle(.remote(.main, .field))
                    .disabled(isBusy || address.allSatisfy(\.isWhitespace))
            }
            if let problem { Problem(text: problem) }
            // With an address, the app stays there although another machine may answer.
            if !app.preferences.address.isEmpty {
                Button {
                    address = ""
                    connect(to: "")
                } label: { Text(verbatim: app.words("Search the network")) }
                    .buttonStyle(.remote(.soft, .field))
                    .disabled(isBusy)
            }
        }
        .onAppear { address = app.preferences.address }
        .onChange(of: address) { problem = nil }
    }

    private func connect(to address: String) {
        isTyping = false
        isBusy = true
        Task {
            problem = await app.connect(to: address)
            isBusy = false
        }
    }
}

/// A song list file from another installation of the app.
private struct ImportCard: View {
    @Environment(AppModel.self) private var app
    @State private var isChoosing = false
    @State private var isBusy = false
    @State private var problem: String?

    var body: some View {
        Card {
            Paragraph(
                app.words("Not reachable from here? Import a song list file copied from another installation of this app."))
            Button {
                problem = nil
                isChoosing = true
            } label: {
                HStack(spacing: 8) {
                    if isBusy { ProgressView().controlSize(.small) }
                    Text(verbatim: app.words("Import a song list"))
                }
            }
            .buttonStyle(.remote(.soft, .field))
            .disabled(isBusy)
            if let problem { Problem(text: problem) }
        }
        // A `.db` file has no type that every system knows.
        .fileImporter(isPresented: $isChoosing, allowedContentTypes: [.data]) { choice in
            switch choice {
            case .success(let file):
                isBusy = true
                Task {
                    problem = await app.importSongs(from: file)
                    isBusy = false
                }
            case .failure(let error): problem = error.localizedDescription
            }
        }
    }
}

private struct DemoCard: View {
    @Environment(AppModel.self) private var app

    var body: some View {
        Card {
            Paragraph(app.words("No karaoke machine here? Look around with a simulated one and invented songs."))
            Button { Task { await app.ask { try await $0.startDemo() } } } label: {
                Text(verbatim: app.words("Try the demo"))
            }
            .buttonStyle(.remote(.soft, .field))
        }
    }
}

private struct Card<Content: View>: View {
    @ViewBuilder let content: Content

    var body: some View {
        VStack(alignment: .leading, spacing: 8) { content }
            .padding(16)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(Color(.surface), in: .rect(cornerRadius: 16))
    }
}

private struct Paragraph: View {
    let text: String

    init(_ text: String) { self.text = text }

    var body: some View {
        Text(verbatim: text)
            .font(.label)
            .foregroundStyle(Color(.text))
            .fixedSize(horizontal: false, vertical: true)
            .frame(maxWidth: .infinity, alignment: .leading)
    }
}

/// Why the last press did nothing, under its button.
private struct Problem: View {
    let text: String

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 6) {
            Mark(.alert, size: 14)
            Text(verbatim: text).fixedSize(horizontal: false, vertical: true)
        }
        .font(.label)
        .foregroundStyle(Color(.alert))
        .accessibilityElement(children: .combine)
        .accessibilityIdentifier("problem")
        .onAppear { AccessibilityNotification.Announcement(text).post() }
    }
}
