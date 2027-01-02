import SwiftUI

/// Which folders a song goes in: each folder with a star, and a box for a new one.
///
/// One tap files the song, and the same tap takes it out again. The list closes after it, unless somebody
/// asked for more folders.
///
/// It is what the star opens: a popover on a wide screen and a sheet on a phone. `.folderSheet()` gives it its
/// size in both.
struct FolderPicker: View {
    struct Folder: Identifiable, Equatable {
        let id: Int
        let name: String
        /// Whether the song is in it.
        let holds: Bool
        let songs: Int
    }

    let title: String
    var artist = ""
    let folders: [Folder]
    /// Why nothing was filed. The list then stays open.
    var problem: String?
    /// Whether the list stays open for another folder.
    var isMany = false
    let toggle: (Int) -> Void
    /// Makes a folder. The list stays open, because the song is not in it yet.
    let make: (String) -> Void
    let more: () -> Void
    let close: () -> Void

    @Environment(\.words) private var words
    @State private var name = ""
    @FocusState private var isNaming: Bool

    var body: some View {
        VStack(alignment: .leading, spacing: 12) {
            heading
            if let problem {
                Text(verbatim: problem)
                    .font(.label)
                    .foregroundStyle(Color(.alert))
                    .fixedSize(horizontal: false, vertical: true)
            }
            VStack(spacing: 0) {
                ForEach(folders) { folder in
                    row(folder)
                    RowLine()
                }
            }
            box
            Button(action: isMany ? close : more) { Text(verbatim: isMany ? words("Done") : words("Add to more than one…")) }
                .buttonStyle(.remote(isMany ? .main : .plain, .field))
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        // With no folder, a name is the only thing to give.
        .onAppear { if folders.isEmpty { isNaming = true } }
    }

    private var heading: some View {
        HStack(alignment: .top, spacing: 8) {
            VStack(alignment: .leading, spacing: 2) {
                Text(verbatim: title).font(.headline).foregroundStyle(Color(.text))
                if !artist.isEmpty {
                    Text(verbatim: artist).font(.label).foregroundStyle(Color(.textDim))
                }
            }
            .fixedSize(horizontal: false, vertical: true)
            .frame(maxWidth: .infinity, minHeight: touchTarget, alignment: .leading)
            .accessibilityElement(children: .combine)
            .accessibilityAddTraits(.isHeader)
            IconButton(label: words("Close"), icon: .close, action: close)
        }
    }

    private func row(_ folder: Folder) -> some View {
        Button { toggle(folder.id) } label: {
            HStack(spacing: 12) {
                Mark(folder.holds ? .starOn : .star, size: 22)
                    .foregroundStyle(Color(folder.holds ? .nowMark : .textDim))
                Text(verbatim: folder.name)
                    .font(.body.weight(folder.holds ? .semibold : .regular))
                    .foregroundStyle(Color(.text))
                    .multilineTextAlignment(.leading)
                    .fixedSize(horizontal: false, vertical: true)
                    .frame(maxWidth: .infinity, alignment: .leading)
                Text(verbatim: "\(folder.songs)")
                    .font(.detail.monospacedDigit())
                    .foregroundStyle(Color(.textDim))
            }
            .padding(.vertical, 6)
            .frame(minHeight: touchTarget)
            .contentShape(.rect)
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(folder.holds ? .isSelected : [])
        .accessibilityIdentifier("folder-\(folder.name)")
    }

    private var box: some View {
        ViewThatFits(in: .horizontal) {
            HStack(spacing: 8) {
                field.besideItsButton(160)
                add
            }
            VStack(alignment: .leading, spacing: 8) {
                field
                add
            }
        }
    }

    private var field: some View {
        TextField(
            words("New folder name"), text: $name,
            prompt: Text(verbatim: words("New folder…")).foregroundStyle(Color(.textDim))
        )
        .fieldBox()
        #if os(iOS)
        .textInputAutocapitalization(.words)
        #endif
        .focused($isNaming)
        .submitLabel(.done)
        .onSubmit(send)
        .accessibilityLabel(words("New folder name"))
        .accessibilityIdentifier("new-folder")
    }

    private var add: some View {
        Button(action: send) { Text(verbatim: words("Add")) }
            .buttonStyle(.remote(.soft, .field))
            .accessibilityIdentifier("new-folder-add")
    }

    private func send() {
        make(name)
        // An empty name stays, with the reason above it.
        if !name.trimmingCharacters(in: .whitespaces).isEmpty { name = "" }
    }
}

extension View {
    /// The ground and the sizes of what a row opens over the list.
    func folderSheet() -> some View {
        ScrollView { padding(16) }
            .scrollBounceBehavior(.basedOnSize)
            .frame(minWidth: 320, idealWidth: 380)
            .background(Color(.raised))
            .presentationDetents([.medium, .large])
            .presentationBackground(Color(.raised))
    }

    /// The box around a text field.
    func fieldBox() -> some View {
        textFieldStyle(.plain)
            .autocorrectionDisabled()
            .foregroundStyle(Color(.text))
            .padding(.horizontal, 12)
            .frame(minHeight: touchTarget)
            .background(Color(.surface), in: .rect(cornerRadius: 12))
            .overlay(RoundedRectangle(cornerRadius: 12).strokeBorder(Color(.divider)))
    }

    /// A text field that shares its line with a button when `ViewThatFits` finds room. The width it asks for does
    /// not follow its text. Otherwise the choice would change while somebody types, and the field of the other
    /// layout has neither the keyboard nor the key that was just pressed.
    func besideItsButton(_ width: CGFloat) -> some View {
        frame(minWidth: width, idealWidth: width, maxWidth: .infinity)
    }
}

/// A whole sheet: its title, and the button that closes it.
struct SheetFrame<Content: View>: View {
    let title: String
    let close: () -> Void
    @ViewBuilder let content: Content

    @Environment(\.words) private var words

    var body: some View {
        NavigationStack {
            content
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .background(Color(.screen))
                .navigationTitle(Text(verbatim: title))
                #if os(iOS)
                .navigationBarTitleDisplayMode(.inline)
                #endif
                .toolbar {
                    ToolbarItem(placement: .confirmationAction) {
                        Button(action: close) { Text(verbatim: words("Close")) }
                    }
                }
        }
        #if os(macOS)
        .frame(minWidth: 480, minHeight: 480)
        #endif
    }
}

#if DEBUG
struct FolderPickerSamples: View {
    @State private var held: Set<Int> = [2]
    @State private var isMany = false
    @State private var showsSheet = false

    var body: some View {
        VStack(alignment: .leading, spacing: 40) {
            picker(
                "Paper Lanterns", "The Tin Sparrows",
                [(1, "Duets", 12), (2, "Para cantar em dupla", 8), (3, "Friday", 41)])
            picker(
                "Quando a Chuva Voltar Pela Janela da Cozinha e Molhar Todas as Partituras",
                "Orquestra Popular dos Amigos do Bairro de Cima",
                [(4, "Songs that everybody at the table knows by heart", 1134)],
                problem: "Essa pasta já existe.", isMany: true
            )
            .environment(\.words, Samples.portuguese)
            Button { showsSheet = true } label: { Text(verbatim: "Open a sheet") }.buttonStyle(.remote(.soft))
        }
        .sheet(isPresented: $showsSheet) {
            SheetFrame(title: "Now Playing", close: { showsSheet = false }) {
                ScrollView { PlayerSamples().padding(16) }
            }
        }
    }

    private func picker(
        _ title: String, _ artist: String, _ folders: [(Int, String, Int)], problem: String? = nil,
        isMany always: Bool = false
    ) -> some View {
        FolderPicker(
            title: title, artist: artist,
            folders: folders.map { .init(id: $0.0, name: $0.1, holds: held.contains($0.0), songs: $0.2) },
            problem: problem, isMany: always || isMany,
            toggle: { held.formSymmetricDifference([$0]) }, make: { _ in }, more: { isMany = true },
            close: { isMany = false })
    }
}

#Preview("Light") { FolderPickerSamples().sample(.light) }
#Preview("Dark") { FolderPickerSamples().sample(.dark) }
#Preview("Largest text") { FolderPickerSamples().sample(.largest) }
#endif
