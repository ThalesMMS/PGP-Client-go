import Cocoa
import CryptoKit
import UniformTypeIdentifiers

final class ShareViewController: NSViewController {
    private static let fileURLTypeIdentifier = UTType.fileURL.identifier
    private static let fallbackTypeIdentifiers = [
        UTType.item.identifier,
        UTType.content.identifier,
        UTType.data.identifier
    ]

    private var fileURLs: [URL] = []
    private var recipients: [SharedRecipient] = []
    private var selectedRecipientIDs = Set<String>()
    private var recipientSearchText = ""
    private var isLoadingFiles = true
    private var isEncrypting = false
    private var errorMessage: String?

    private let rootStack = NSStackView()
    private let recipientsStack = NSStackView()
    private let recipientSearchField = NSSearchField()
    private let selectedCountLabel = NSTextField(labelWithString: "")
    private let encryptButton = NSButton(
        title: NSLocalizedString("shareext.encrypt", comment: "Share extension encrypt action"),
        target: nil,
        action: nil
    )

    override func loadView() {
        view = NSView(frame: NSRect(x: 0, y: 0, width: 480, height: 600))
        view.wantsLayer = true
        view.layer?.backgroundColor = NSColor.windowBackgroundColor.cgColor

        rootStack.orientation = .vertical
        rootStack.alignment = .leading
        rootStack.spacing = 16
        rootStack.edgeInsets = NSEdgeInsets(top: 20, left: 24, bottom: 20, right: 24)
        rootStack.translatesAutoresizingMaskIntoConstraints = false
        view.addSubview(rootStack)

        NSLayoutConstraint.activate([
            rootStack.leadingAnchor.constraint(equalTo: view.leadingAnchor),
            rootStack.trailingAnchor.constraint(equalTo: view.trailingAnchor),
            rootStack.topAnchor.constraint(equalTo: view.topAnchor),
            rootStack.bottomAnchor.constraint(equalTo: view.bottomAnchor),
        ])
    }

    override func viewDidLoad() {
        super.viewDidLoad()
        recipients = loadSharedRecipients()
        render()
        extractSharedFiles(completion: { [weak self] urls in
            guard let self else {
                return
            }
            self.isLoadingFiles = false
            self.fileURLs = urls
            self.errorMessage = urls.isEmpty ? NSLocalizedString("shareext.no_supported_files", comment: "Share extension no supported files error") : nil
            self.render()
        })
    }

    private func render() {
        clear(rootStack)
        rootStack.addArrangedSubview(header())
        if let errorMessage {
            rootStack.addArrangedSubview(errorView(message: errorMessage))
            rootStack.addArrangedSubview(spacer())
            rootStack.addArrangedSubview(separator())
            rootStack.addArrangedSubview(actions())
            refreshSelectionState()
            return
        }
        rootStack.addArrangedSubview(sectionTitle("shareext.files_to_encrypt"))
        rootStack.addArrangedSubview(fileList())
        rootStack.addArrangedSubview(separator())
        rootStack.addArrangedSubview(sectionTitle("shareext.recipients"))
        rootStack.addArrangedSubview(recipientList())
        rootStack.addArrangedSubview(spacer())
        rootStack.addArrangedSubview(separator())
        rootStack.addArrangedSubview(actions())
        refreshSelectionState()
    }

    private func header() -> NSView {
        let stack = NSStackView()
        stack.orientation = .vertical
        stack.alignment = .leading
        stack.spacing = 6

        let title = NSTextField(labelWithString: NSLocalizedString("shareext.encrypt_files", comment: "Share extension title"))
        title.font = .systemFont(ofSize: 22, weight: .semibold)
        stack.addArrangedSubview(title)

        let subtitle = NSTextField(wrappingLabelWithString: NSLocalizedString("shareext.select_recipients", comment: "Share extension recipient selection guidance"))
        subtitle.font = .systemFont(ofSize: 13)
        subtitle.textColor = .secondaryLabelColor
        stack.addArrangedSubview(subtitle)
        return stack
    }

    private func sectionTitle(_ key: String) -> NSTextField {
        let label = NSTextField(labelWithString: NSLocalizedString(key, comment: "Share extension section title"))
        label.font = .systemFont(ofSize: 13, weight: .semibold)
        return label
    }

    private func fileList() -> NSView {
        let stack = NSStackView()
        stack.orientation = .vertical
        stack.alignment = .leading
        stack.spacing = 5
        if isEncrypting {
            stack.addArrangedSubview(row(primary: NSLocalizedString("shareext.encrypting_files", comment: "Share extension encrypting files state"), secondary: nil))
        }
        for url in fileURLs {
            stack.addArrangedSubview(row(primary: url.lastPathComponent, secondary: fileSize(url)))
        }
        if fileURLs.isEmpty && isLoadingFiles {
            stack.addArrangedSubview(row(primary: NSLocalizedString("shareext.loading_files", comment: "Share extension loading files state"), secondary: nil))
        } else if fileURLs.isEmpty {
            stack.addArrangedSubview(row(primary: NSLocalizedString("shareext.no_supported_files", comment: "Share extension no supported files error"), secondary: nil))
        }
        return stack
    }

    private func recipientList() -> NSView {
        recipientsStack.orientation = .vertical
        recipientsStack.alignment = .leading
        recipientsStack.spacing = 6
        clear(recipientsStack)

        if !recipients.isEmpty {
            configureRecipientSearchField()
            recipientsStack.addArrangedSubview(recipientSearchField)
        }

        for recipient in filteredRecipients() {
            let checkbox = NSButton(checkboxWithTitle: recipient.title, target: self, action: #selector(toggleRecipient(_:)))
            checkbox.identifier = NSUserInterfaceItemIdentifier(recipient.fingerprint)
            checkbox.state = selectedRecipientIDs.contains(recipient.fingerprint) ? .on : .off
            checkbox.toolTip = recipient.fingerprint
            checkbox.lineBreakMode = .byTruncatingTail
            recipientsStack.addArrangedSubview(checkbox)
        }
        if recipients.isEmpty {
            recipientsStack.addArrangedSubview(emptyRecipientsView())
        }

        selectedCountLabel.font = .systemFont(ofSize: 12)
        selectedCountLabel.textColor = .secondaryLabelColor
        recipientsStack.addArrangedSubview(selectedCountLabel)
        return recipientsStack
    }

    private func emptyRecipientsView() -> NSView {
        let stack = NSStackView()
        stack.orientation = .vertical
        stack.alignment = .leading
        stack.spacing = 4

        let title = NSTextField(labelWithString: NSLocalizedString("shareext.no_keys_available", comment: "Share extension no keys title"))
        title.font = .systemFont(ofSize: 12, weight: .semibold)
        stack.addArrangedSubview(title)

        let message = NSTextField(wrappingLabelWithString: NSLocalizedString("shareext.open_app_to_refresh_keys", comment: "Share extension no keys recovery"))
        message.font = .systemFont(ofSize: 12)
        message.textColor = .secondaryLabelColor
        stack.addArrangedSubview(message)
        return stack
    }

    private func configureRecipientSearchField() {
        recipientSearchField.placeholderString = NSLocalizedString("shareext.search_recipients", comment: "Share extension recipient search placeholder")
        recipientSearchField.stringValue = recipientSearchText
        recipientSearchField.target = self
        recipientSearchField.action = #selector(searchRecipients(_:))
        recipientSearchField.sendsSearchStringImmediately = true
        recipientSearchField.sendsWholeSearchString = false
    }

    private func filteredRecipients() -> [SharedRecipient] {
        let query = recipientSearchText.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !query.isEmpty else {
            return recipients
        }
        return recipients.filter { recipient in
            recipient.displayName.localizedCaseInsensitiveContains(query)
                || recipient.fingerprint.localizedCaseInsensitiveContains(query)
                || recipient.title.localizedCaseInsensitiveContains(query)
        }
    }

    private func errorView(message: String) -> NSView {
        let stack = NSStackView()
        stack.orientation = .vertical
        stack.alignment = .leading
        stack.spacing = 8

        let title = NSTextField(labelWithString: NSLocalizedString("shareext.encrypt_files", comment: "Share extension title"))
        title.font = .systemFont(ofSize: 15, weight: .semibold)
        stack.addArrangedSubview(title)

        let messageLabel = NSTextField(wrappingLabelWithString: message)
        messageLabel.font = .systemFont(ofSize: 13)
        messageLabel.textColor = .secondaryLabelColor
        stack.addArrangedSubview(messageLabel)
        return stack
    }

    private func actions() -> NSView {
        let stack = NSStackView()
        stack.orientation = .horizontal
        stack.alignment = .centerY
        stack.spacing = 12

        let cancel = NSButton(
            title: NSLocalizedString("shareext.cancel", comment: "Share extension cancel action"),
            target: self,
            action: #selector(cancel)
        )
        cancel.bezelStyle = .rounded

        encryptButton.target = self
        encryptButton.action = #selector(encryptSelectedFiles)
        encryptButton.bezelStyle = .rounded
        encryptButton.keyEquivalent = "\r"

        stack.addArrangedSubview(cancel)
        stack.addArrangedSubview(spacer())
        stack.addArrangedSubview(encryptButton)
        return stack
    }

    private func row(primary: String, secondary: String?) -> NSView {
        let stack = NSStackView()
        stack.orientation = .horizontal
        stack.alignment = .firstBaseline
        stack.spacing = 8

        let primaryLabel = NSTextField(labelWithString: primary)
        primaryLabel.lineBreakMode = .byTruncatingMiddle
        stack.addArrangedSubview(primaryLabel)
        stack.addArrangedSubview(spacer())

        if let secondary {
            let secondaryLabel = NSTextField(labelWithString: secondary)
            secondaryLabel.font = .systemFont(ofSize: 11)
            secondaryLabel.textColor = .tertiaryLabelColor
            stack.addArrangedSubview(secondaryLabel)
        }
        return stack
    }

    private func separator() -> NSView {
        let line = NSBox()
        line.boxType = .separator
        return line
    }

    private func spacer() -> NSView {
        let spacer = NSView()
        spacer.setContentHuggingPriority(.defaultLow, for: .horizontal)
        spacer.setContentHuggingPriority(.defaultLow, for: .vertical)
        return spacer
    }

    private func clear(_ stack: NSStackView) {
        for subview in stack.arrangedSubviews {
            stack.removeArrangedSubview(subview)
            subview.removeFromSuperview()
        }
    }

    private func fileSize(_ url: URL) -> String? {
        guard let values = try? url.resourceValues(forKeys: [.fileSizeKey]),
              let bytes = values.fileSize else {
            return nil
        }
        return ByteCountFormatter.string(fromByteCount: Int64(bytes), countStyle: .file)
    }

    private func extractSharedFiles(completion: @escaping ([URL]) -> Void) {
        guard let items = extensionContext?.inputItems as? [NSExtensionItem] else {
            completion([])
            return
        }
        let providers = items
            .flatMap { $0.attachments ?? [] }
        guard !providers.isEmpty else {
            completion([])
            return
        }

        let group = DispatchGroup()
        let lock = NSLock()
        var results = Array<URL?>(repeating: nil, count: providers.count)
        for (index, provider) in providers.enumerated() {
            group.enter()
            fileURL(from: provider) { url in
                lock.lock()
                results[index] = url
                lock.unlock()
                group.leave()
            }
        }
        group.notify(queue: .main) {
            completion(results.compactMap { $0 })
        }
    }

    private func fileURL(from provider: NSItemProvider, completion: @escaping (URL?) -> Void) {
        if provider.hasItemConformingToTypeIdentifier(Self.fileURLTypeIdentifier) {
            directFileURL(from: provider) { [weak self] url in
                guard let self else {
                    completion(url)
                    return
                }
                if let url {
                    completion(url)
                    return
                }
                self.fileRepresentation(from: provider) { fileURL in
                    if let fileURL {
                        completion(fileURL)
                    } else {
                        self.dataRepresentation(from: provider, completion: completion)
                    }
                }
            }
            return
        }
        fileRepresentation(from: provider) { [weak self] url in
            if let url {
                completion(url)
            } else {
                guard let self else {
                    completion(nil)
                    return
                }
                self.dataRepresentation(from: provider, completion: completion)
            }
        }
    }

    private func directFileURL(from provider: NSItemProvider, completion: @escaping (URL?) -> Void) {
        provider.loadItem(forTypeIdentifier: Self.fileURLTypeIdentifier, options: nil) { item, error in
            if let error {
                NSLog("ShareViewController: Failed to load file URL: \(error.localizedDescription)")
            }
            completion(Self.url(from: item))
        }
    }

    private static func url(from item: NSSecureCoding?) -> URL? {
        if let url = item as? URL {
            return url
        }
        if let data = item as? Data {
            return URL(dataRepresentation: data, relativeTo: nil)
        }
        return nil
    }

    private func fileRepresentation(from provider: NSItemProvider, completion: @escaping (URL?) -> Void) {
        loadFirstFileRepresentation(from: provider, typeIdentifiers: candidateTypeIdentifiers(for: provider), index: 0, completion: completion)
    }

    private func loadFirstFileRepresentation(
        from provider: NSItemProvider,
        typeIdentifiers: [String],
        index: Int,
        completion: @escaping (URL?) -> Void
    ) {
        guard index < typeIdentifiers.count else {
            completion(nil)
            return
        }
        let typeIdentifier = typeIdentifiers[index]
        loadFileRepresentation(from: provider, typeIdentifier: typeIdentifier) { [weak self] url in
            if let url {
                completion(url)
            } else {
                guard let self else {
                    completion(nil)
                    return
                }
                self.loadFirstFileRepresentation(
                    from: provider,
                    typeIdentifiers: typeIdentifiers,
                    index: index + 1,
                    completion: completion
                )
            }
        }
    }

    private func loadFileRepresentation(from provider: NSItemProvider, typeIdentifier: String, completion: @escaping (URL?) -> Void) {
        let suggestedName = provider.suggestedName
        provider.loadFileRepresentation(forTypeIdentifier: typeIdentifier) { url, error in
            if let error {
                NSLog("ShareViewController: Failed to load file representation for \(typeIdentifier): \(error.localizedDescription)")
            } else if let url {
                completion(Self.copyTemporaryFile(
                    at: url,
                    suggestedName: suggestedName ?? url.lastPathComponent,
                    typeIdentifier: typeIdentifier
                ))
                return
            }
            completion(nil)
        }
    }

    private func dataRepresentation(from provider: NSItemProvider, completion: @escaping (URL?) -> Void) {
        loadFirstDataRepresentation(from: provider, typeIdentifiers: candidateTypeIdentifiers(for: provider), index: 0, completion: completion)
    }

    private func loadFirstDataRepresentation(
        from provider: NSItemProvider,
        typeIdentifiers: [String],
        index: Int,
        completion: @escaping (URL?) -> Void
    ) {
        guard index < typeIdentifiers.count else {
            completion(nil)
            return
        }
        let typeIdentifier = typeIdentifiers[index]
        loadDataRepresentation(from: provider, typeIdentifier: typeIdentifier) { [weak self] url in
            if let url {
                completion(url)
            } else {
                guard let self else {
                    completion(nil)
                    return
                }
                self.loadFirstDataRepresentation(
                    from: provider,
                    typeIdentifiers: typeIdentifiers,
                    index: index + 1,
                    completion: completion
                )
            }
        }
    }

    private func loadDataRepresentation(from provider: NSItemProvider, typeIdentifier: String, completion: @escaping (URL?) -> Void) {
        let suggestedName = provider.suggestedName
        provider.loadDataRepresentation(forTypeIdentifier: typeIdentifier) { data, error in
            if let error {
                NSLog("ShareViewController: Failed to load data representation for \(typeIdentifier): \(error.localizedDescription)")
            } else if let data {
                completion(Self.writeTemporaryFile(data, suggestedName: suggestedName, typeIdentifier: typeIdentifier))
                return
            }
            completion(nil)
        }
    }

    private func candidateTypeIdentifiers(for provider: NSItemProvider) -> [String] {
        var identifiers = provider.registeredTypeIdentifiers
        for fallback in Self.fallbackTypeIdentifiers where provider.hasItemConformingToTypeIdentifier(fallback) {
            if !identifiers.contains(fallback) {
                identifiers.append(fallback)
            }
        }
        return identifiers
    }

    private static func copyTemporaryFile(at url: URL, suggestedName: String?, typeIdentifier: String) -> URL? {
        do {
            let destination = try temporaryFileURL(
                suggestedName: suggestedName ?? url.lastPathComponent,
                typeIdentifier: typeIdentifier
            )
            try FileManager.default.copyItem(at: url, to: destination)
            return destination
        } catch {
            NSLog("ShareViewController: Failed to copy file representation: \(error.localizedDescription)")
            return nil
        }
    }

    private static func writeTemporaryFile(_ data: Data, suggestedName: String?, typeIdentifier: String) -> URL? {
        do {
            let destination = try temporaryFileURL(suggestedName: suggestedName, typeIdentifier: typeIdentifier)
            try data.write(to: destination, options: .atomic)
            return destination
        } catch {
            NSLog("ShareViewController: Failed to write data representation: \(error.localizedDescription)")
            return nil
        }
    }

    private static func temporaryFileURL(suggestedName: String?, typeIdentifier: String) throws -> URL {
        let directory = FileManager.default.temporaryDirectory
            .appendingPathComponent("PGPClientGo-ShareItemFileLoader", isDirectory: true)
        try FileManager.default.createDirectory(at: directory, withIntermediateDirectories: true)
        try excludeFromBackups(directory)

        var fileName = sanitizedFileName(suggestedName)
        if URL(fileURLWithPath: fileName).pathExtension.isEmpty,
           let fileExtension = UTType(typeIdentifier)?.preferredFilenameExtension {
            fileName += ".\(fileExtension)"
        }
        return directory.appendingPathComponent("\(UUID().uuidString)-\(fileName)")
    }

    private static func excludeFromBackups(_ directory: URL) throws {
        var values = URLResourceValues()
        values.isExcludedFromBackup = true
        var directory = directory
        try directory.setResourceValues(values)
    }

    private static func sanitizedFileName(_ suggestedName: String?) -> String {
        let fallback = "shared-item"
        let trimmedName = suggestedName?.trimmingCharacters(in: .whitespacesAndNewlines)
        let rawName: String
        if let trimmedName, !trimmedName.isEmpty {
            rawName = trimmedName
        } else {
            rawName = fallback
        }
        let lastPathComponent = URL(fileURLWithPath: rawName).lastPathComponent
        return lastPathComponent.isEmpty ? fallback : lastPathComponent
    }

    private func loadSharedRecipients() -> [SharedRecipient] {
        guard let container = FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: SharedConfiguration.appGroupIdentifier) else {
            return []
        }
        let url = container.appendingPathComponent(SharedConfiguration.sharedKeysFileName)
        guard let text = try? String(contentsOf: url, encoding: .utf8) else {
            return []
        }
        return SharedRecipient.parseArmoredBundle(text)
    }

    @objc private func toggleRecipient(_ sender: NSButton) {
        guard let fingerprint = sender.identifier?.rawValue else {
            return
        }
        if sender.state == .on {
            selectedRecipientIDs.insert(fingerprint)
        } else {
            selectedRecipientIDs.remove(fingerprint)
        }
        refreshSelectionState()
    }

    private func refreshSelectionState() {
        encryptButton.title = isEncrypting
            ? NSLocalizedString("shareext.encrypting_files", comment: "Share extension encrypting files state")
            : NSLocalizedString("shareext.encrypt", comment: "Share extension encrypt action")
        selectedCountLabel.stringValue = String.localizedStringWithFormat(
            NSLocalizedString("shareext.selected_count", comment: "Share extension selected recipient count"),
            selectedRecipientIDs.count
        )
        encryptButton.isEnabled = !isEncrypting && errorMessage == nil && !isLoadingFiles && !fileURLs.isEmpty && !selectedRecipientIDs.isEmpty
    }

    @objc private func searchRecipients(_ sender: NSSearchField) {
        recipientSearchText = sender.stringValue
        render()
    }

    @objc private func encryptSelectedFiles() {
        guard errorMessage == nil else {
            return
        }
        guard !fileURLs.isEmpty else {
            showError(NSLocalizedString("shareext.no_supported_files", comment: "Share extension no supported files error"))
            return
        }
        guard let helperURL = shareEncryptHelperURL(),
              let container = FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: SharedConfiguration.appGroupIdentifier) else {
            showError(NSLocalizedString("shareext.helper_unavailable", comment: "Share extension missing encryption helper error"))
            return
        }
        let keysURL = container.appendingPathComponent(SharedConfiguration.sharedKeysFileName)
        guard FileManager.default.isReadableFile(atPath: keysURL.path) else {
            showError(NSLocalizedString("shareext.no_keys_available", comment: "Share extension no keys title"))
            return
        }

        let files = fileURLs
        let recipients = Array(selectedRecipientIDs).sorted()
        isEncrypting = true
        errorMessage = nil
        render()
        DispatchQueue.global(qos: .userInitiated).async { [weak self] in
            guard let self else {
                return
            }
            do {
                try self.encryptFilesInExtension(files: files, recipients: recipients, helperURL: helperURL, keysURL: keysURL, container: container)
                DispatchQueue.main.async {
                    self.extensionContext?.completeRequest(returningItems: nil)
                }
            } catch {
                DispatchQueue.main.async {
                    self.isEncrypting = false
                    let message = String.localizedStringWithFormat(
                        NSLocalizedString("shareext.encryption_failed", comment: "Share extension encryption failed error"),
                        error.localizedDescription
                    )
                    self.showError(message)
                }
            }
        }
    }

    private func shareEncryptHelperURL() -> URL? {
        let appContentsURL = Bundle.main.bundleURL
            .deletingLastPathComponent()
            .deletingLastPathComponent()
        let helperURL = appContentsURL
            .appendingPathComponent("Helpers", isDirectory: true)
            .appendingPathComponent(SharedConfiguration.shareHelperExecutableName)
        guard FileManager.default.isExecutableFile(atPath: helperURL.path) else {
            return nil
        }
        return helperURL
    }

    private func encryptFilesInExtension(files: [URL], recipients: [String], helperURL: URL, keysURL: URL, container: URL) throws {
        let workDirectory = container
            .appendingPathComponent("ShareEncryption", isDirectory: true)
            .appendingPathComponent(UUID().uuidString, isDirectory: true)
        try FileManager.default.createDirectory(at: workDirectory, withIntermediateDirectories: true)
        try Self.excludeFromBackups(workDirectory)
        defer {
            try? FileManager.default.removeItem(at: workDirectory)
        }

        for fileURL in files {
            let stagedInput = workDirectory.appendingPathComponent("\(UUID().uuidString)-\(Self.sanitizedFileName(fileURL.lastPathComponent))")
            let stagedOutput = stagedInput.appendingPathExtension("gpg")
            try FileManager.default.copyItem(at: fileURL, to: stagedInput)
            try runShareEncryptHelper(helperURL: helperURL, keysURL: keysURL, recipients: recipients, inputURL: stagedInput, outputURL: stagedOutput)
            let finalOutput = try encryptedOutputURL(for: fileURL)
            try FileManager.default.copyItem(at: stagedOutput, to: finalOutput)
        }
    }

    private func runShareEncryptHelper(helperURL: URL, keysURL: URL, recipients: [String], inputURL: URL, outputURL: URL) throws {
        let process = Process()
        process.executableURL = helperURL
        var arguments = [
            "share-encrypt",
            "--keys",
            keysURL.path,
        ]
        for recipient in recipients {
            arguments.append("--recipient")
            arguments.append(recipient)
        }
        arguments.append(inputURL.path)
        arguments.append(outputURL.path)
        process.arguments = arguments

        let standardError = Pipe()
        process.standardError = standardError
        process.standardOutput = Pipe()
        try process.run()
        process.waitUntilExit()
        guard process.terminationStatus == 0 else {
            let data = standardError.fileHandleForReading.readDataToEndOfFile()
            let message = String(data: data, encoding: .utf8)?
                .trimmingCharacters(in: .whitespacesAndNewlines)
            if let message, !message.isEmpty {
                throw ShareEncryptionError.helperFailed(message)
            }
            throw ShareEncryptionError.helperFailed("exit \(process.terminationStatus)")
        }
    }

    private func encryptedOutputURL(for fileURL: URL) throws -> URL {
        let directory = fileURL.deletingLastPathComponent()
        let baseName = "\(fileURL.lastPathComponent).gpg"
        var candidate = directory.appendingPathComponent(baseName)
        var suffix = 2
        while FileManager.default.fileExists(atPath: candidate.path) {
            candidate = directory.appendingPathComponent("\(fileURL.lastPathComponent) \(suffix).gpg")
            suffix += 1
        }
        return candidate
    }

    private func writeShareHandoff() {
        guard let container = FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: SharedConfiguration.appGroupIdentifier) else {
            return
        }
        let handoff = ShareHandoff(
            files: fileURLs.map(\.path),
            recipients: Array(selectedRecipientIDs).sorted(),
            createdAt: Date()
        )
        guard let data = try? JSONEncoder().encode(handoff) else {
            return
        }
        try? data.write(to: container.appendingPathComponent(SharedConfiguration.shareHandoffFileName), options: .atomic)
    }

    private func openSharedFilesInContainingApp() {
        guard !fileURLs.isEmpty else {
            showError(NSLocalizedString("shareext.no_supported_files", comment: "Share extension no supported files error"))
            return
        }
        guard let appURL = NSWorkspace.shared.urlForApplication(withBundleIdentifier: SharedConfiguration.mainAppBundleIdentifier) else {
            showError(NSLocalizedString("shareext.unable_to_open_app", comment: "Share extension unable to open app error"))
            return
        }
        NSWorkspace.shared.open(
            fileURLs,
            withApplicationAt: appURL,
            configuration: NSWorkspace.OpenConfiguration(),
            completionHandler: { [weak self] _, error in
                DispatchQueue.main.async {
                    if let error {
                        NSLog("ShareViewController: Failed to open containing app: \(error.localizedDescription)")
                        self?.showError(NSLocalizedString("shareext.unable_to_open_app", comment: "Share extension unable to open app error"))
                        return
                    }
                    self?.extensionContext?.completeRequest(returningItems: nil)
                }
            }
        )
    }

    private func showError(_ message: String) {
        isLoadingFiles = false
        errorMessage = message
        render()
    }

    @objc private func cancel() {
        extensionContext?.cancelRequest(withError: NSError(domain: "com.thalesmms.pgpclientgo.share", code: -1))
    }
}

private struct ShareHandoff: Encodable {
    let files: [String]
    let recipients: [String]
    let createdAt: Date
}

private enum ShareEncryptionError: LocalizedError {
    case helperFailed(String)

    var errorDescription: String? {
        switch self {
        case .helperFailed(let message):
            return message
        }
    }
}

private struct SharedRecipient {
    let fingerprint: String
    let displayName: String

    var title: String {
        let suffix = fingerprint.suffix(16)
        return "\(displayName) (\(suffix))"
    }

    static func parseArmoredBundle(_ text: String) -> [SharedRecipient] {
        armoredBlocks(in: text).compactMap(parseBlock)
    }

    private static func armoredBlocks(in text: String) -> [String] {
        let begin = "-----BEGIN PGP PUBLIC KEY BLOCK-----"
        let end = "-----END PGP PUBLIC KEY BLOCK-----"
        var result: [String] = []
        var remainder = text[...]
        while let start = remainder.range(of: begin),
              let finish = remainder[start.upperBound...].range(of: end) {
            result.append(String(remainder[start.upperBound..<finish.lowerBound]))
            remainder = remainder[finish.upperBound...]
        }
        return result
    }

    private static func parseBlock(_ block: String) -> SharedRecipient? {
        let payload = block
            .split(separator: "\n")
            .map { $0.trimmingCharacters(in: .whitespacesAndNewlines) }
            .filter { !$0.isEmpty && !$0.contains(":") && !$0.hasPrefix("=") }
            .joined()
        guard let data = Data(base64Encoded: payload) else {
            return nil
        }
        let parsed = parsePackets(data)
        guard let fingerprint = parsed.fingerprint else {
            return nil
        }
        return SharedRecipient(
            fingerprint: fingerprint,
            displayName: parsed.userID ?? NSLocalizedString("shareext.openpgp_recipient", comment: "Share extension fallback OpenPGP recipient label")
        )
    }

    private static func parsePackets(_ data: Data) -> (fingerprint: String?, userID: String?) {
        var offset = 0
        var fingerprint: String?
        var userID: String?
        while offset < data.count {
            guard let packet = readPacket(data, offset: &offset) else {
                break
            }
            if packet.tag == 6 && fingerprint == nil {
                fingerprint = v4Fingerprint(packet.body)
            } else if packet.tag == 13 && userID == nil {
                userID = String(data: packet.body, encoding: .utf8)
            }
        }
        return (fingerprint, userID)
    }

    private static func readPacket(_ data: Data, offset: inout Int) -> (tag: Int, body: Data)? {
        guard offset < data.count else {
            return nil
        }
        let first = data[offset]
        offset += 1
        guard first & 0x80 != 0 else {
            return nil
        }

        let tag: Int
        let length: Int?
        if first & 0x40 != 0 {
            tag = Int(first & 0x3f)
            length = readNewPacketLength(data, offset: &offset)
        } else {
            tag = Int((first >> 2) & 0x0f)
            length = readOldPacketLength(data, offset: &offset, lengthType: Int(first & 0x03))
        }
        guard let length, offset + length <= data.count else {
            return nil
        }
        let body = data[offset..<offset + length]
        offset += length
        return (tag, Data(body))
    }

    private static func readNewPacketLength(_ data: Data, offset: inout Int) -> Int? {
        guard offset < data.count else {
            return nil
        }
        let first = Int(data[offset])
        offset += 1
        if first < 192 {
            return first
        }
        if first < 224 {
            guard offset < data.count else {
                return nil
            }
            let second = Int(data[offset])
            offset += 1
            return ((first - 192) << 8) + second + 192
        }
        if first == 255 {
            guard offset + 4 <= data.count else {
                return nil
            }
            let length = data[offset..<offset + 4].reduce(0) { ($0 << 8) + Int($1) }
            offset += 4
            return length
        }
        return nil
    }

    private static func readOldPacketLength(_ data: Data, offset: inout Int, lengthType: Int) -> Int? {
        switch lengthType {
        case 0:
            guard offset < data.count else { return nil }
            defer { offset += 1 }
            return Int(data[offset])
        case 1:
            guard offset + 2 <= data.count else { return nil }
            let length = (Int(data[offset]) << 8) + Int(data[offset + 1])
            offset += 2
            return length
        case 2:
            guard offset + 4 <= data.count else { return nil }
            let length = data[offset..<offset + 4].reduce(0) { ($0 << 8) + Int($1) }
            offset += 4
            return length
        default:
            return data.count - offset
        }
    }

    private static func v4Fingerprint(_ publicKeyBody: Data) -> String? {
        guard publicKeyBody.first == 4, publicKeyBody.count <= 65535 else {
            return nil
        }
        var fingerprintInput = Data([0x99, UInt8(publicKeyBody.count >> 8), UInt8(publicKeyBody.count & 0xff)])
        fingerprintInput.append(publicKeyBody)
        return Insecure.SHA1.hash(data: fingerprintInput)
            .map { String(format: "%02X", $0) }
            .joined()
    }
}
