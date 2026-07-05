import Cocoa
import FinderSync

final class FinderSync: FIFinderSync {
    private let encryptedBadgeIdentifier = "com.thalesmms.pgpclientgo.finder.encrypted"

    override init() {
        super.init()
        if let mountedVolumes = FileManager.default.mountedVolumeURLs(includingResourceValuesForKeys: nil, options: [.skipHiddenVolumes]) {
            FIFinderSyncController.default().directoryURLs = Set(mountedVolumes)
        }
        let encryptedLabel = NSLocalizedString("findersync.badge_encrypted", comment: "Finder badge label for encrypted files")
        if let image = NSImage(systemSymbolName: "lock.fill", accessibilityDescription: encryptedLabel) {
            FIFinderSyncController.default().setBadgeImage(image, label: encryptedLabel, forBadgeIdentifier: encryptedBadgeIdentifier)
        }
    }

    override func requestBadgeIdentifier(for url: URL) {
        let badge = PGPFileAnalyzer.isEncryptedFile(url) ? encryptedBadgeIdentifier : ""
        FIFinderSyncController.default().setBadgeIdentifier(badge, for: url)
    }

    override func menu(for menuKind: FIMenuKind) -> NSMenu? {
        guard menuKind == .contextualMenuForItems,
              let selected = FIFinderSyncController.default().selectedItemURLs(),
              !selected.isEmpty else {
            return nil
        }
        let menu = NSMenu(title: "")
        if selected.contains(where: PGPFileAnalyzer.isEncryptedFile) {
            let title = NSLocalizedString("findersync.decrypt_with_app", comment: "Finder context menu item for decrypting selected files")
            let decrypt = NSMenuItem(title: title, action: #selector(decryptSelectedItems(_:)), keyEquivalent: "")
            decrypt.target = self
            menu.addItem(decrypt)
        }
        let title = NSLocalizedString("findersync.encrypt_with_app", comment: "Finder context menu item for encrypting selected files")
        let encrypt = NSMenuItem(title: title, action: #selector(encryptSelectedItems(_:)), keyEquivalent: "")
        encrypt.target = self
        menu.addItem(encrypt)
        return menu
    }

    @objc private func encryptSelectedItems(_ sender: AnyObject?) {
        guard let selected = FIFinderSyncController.default().selectedItemURLs(),
              !selected.isEmpty else {
            return
        }
        openFilesWithMainApp(selected)
    }

    @objc private func decryptSelectedItems(_ sender: AnyObject?) {
        guard let selected = FIFinderSyncController.default().selectedItemURLs(),
              !selected.isEmpty else {
            return
        }
        let encrypted = selected.filter(PGPFileAnalyzer.isEncryptedFile)
        guard !encrypted.isEmpty else {
            return
        }
        openFilesWithMainApp(encrypted)
    }

    private func openFilesWithMainApp(_ fileURLs: [URL]) {
        guard let appURL = resolveMainAppURL() else {
            Self.forwardErrorToContainingApp(
                title: "PGP Client app not found",
                message: "Install or reopen PGP Client, then try the Finder action again."
            )
            return
        }

        NSWorkspace.shared.open(
            fileURLs,
            withApplicationAt: appURL,
            configuration: NSWorkspace.OpenConfiguration()
        ) { _, error in
            if let error {
                NSLog("Failed to open files with PGP Client: \(error.localizedDescription)")
                Self.forwardErrorToContainingApp(
                    title: "Could not open PGP Client",
                    message: error.localizedDescription
                )
            }
        }
    }

    private func resolveMainAppURL() -> URL? {
        let containingAppURL = Bundle.main.bundleURL
            .deletingLastPathComponent()
            .deletingLastPathComponent()
            .deletingLastPathComponent()

        if containingAppURL.pathExtension == "app",
           FileManager.default.fileExists(atPath: containingAppURL.path),
           Bundle(url: containingAppURL)?.bundleIdentifier == SharedConfiguration.mainAppBundleIdentifier {
            return containingAppURL
        }

        return NSWorkspace.shared.urlForApplication(withBundleIdentifier: SharedConfiguration.mainAppBundleIdentifier)
    }

    private static func forwardErrorToContainingApp(title: String, message: String) {
        NSLog("Finder Sync error: \(title) - \(message)")

        if !FinderSyncErrorQueue.enqueue(title: title, message: message) {
            NSLog("Failed to store Finder Sync error at \(SharedConfiguration.finderSyncErrorsKey)")
        }
    }
}
