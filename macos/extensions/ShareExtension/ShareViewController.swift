import Cocoa

final class ShareViewController: NSViewController {
    override func viewDidAppear() {
        super.viewDidAppear()
        openSharedFilesInContainingApp()
    }

    private func openSharedFilesInContainingApp() {
        guard let items = extensionContext?.inputItems as? [NSExtensionItem],
              let appURL = NSWorkspace.shared.urlForApplication(withBundleIdentifier: SharedConfiguration.mainAppBundleIdentifier) else {
            extensionContext?.completeRequest(returningItems: nil)
            return
        }
        let urls = items
            .flatMap { $0.attachments ?? [] }
            .compactMap { provider -> URL? in
                guard provider.hasItemConformingToTypeIdentifier("public.file-url") else { return nil }
                var result: URL?
                let semaphore = DispatchSemaphore(value: 0)
                provider.loadItem(forTypeIdentifier: "public.file-url", options: nil) { item, _ in
                    result = item as? URL
                    semaphore.signal()
                }
                _ = semaphore.wait(timeout: .now() + 2)
                return result
            }
        if !urls.isEmpty {
            NSWorkspace.shared.open(urls, withApplicationAt: appURL, configuration: NSWorkspace.OpenConfiguration())
        }
        extensionContext?.completeRequest(returningItems: nil)
    }
}
