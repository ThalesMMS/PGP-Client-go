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
            let decrypt = NSMenuItem(title: title, action: #selector(openSelectedItems(_:)), keyEquivalent: "")
            decrypt.target = self
            menu.addItem(decrypt)
        }
        let title = NSLocalizedString("findersync.encrypt_with_app", comment: "Finder context menu item for encrypting selected files")
        let encrypt = NSMenuItem(title: title, action: #selector(openSelectedItems(_:)), keyEquivalent: "")
        encrypt.target = self
        menu.addItem(encrypt)
        return menu
    }

    @objc private func openSelectedItems(_ sender: AnyObject?) {
        guard let selected = FIFinderSyncController.default().selectedItemURLs(),
              let appURL = NSWorkspace.shared.urlForApplication(withBundleIdentifier: SharedConfiguration.mainAppBundleIdentifier) else {
            return
        }
        NSWorkspace.shared.open(selected, withApplicationAt: appURL, configuration: NSWorkspace.OpenConfiguration())
    }
}
