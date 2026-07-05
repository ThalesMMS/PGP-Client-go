import Cocoa
import Quartz

final class PreviewViewController: NSViewController, QLPreviewingController {
    private let label = NSTextField(labelWithString: NSLocalizedString("quicklook_encryption_pgp_encrypted_file", comment: "Quick Look encrypted file title"))

    override func loadView() {
        let view = NSView(frame: NSRect(x: 0, y: 0, width: 480, height: 240))
        label.alignment = .center
        label.font = .systemFont(ofSize: 18, weight: .semibold)
        label.translatesAutoresizingMaskIntoConstraints = false
        view.addSubview(label)
        NSLayoutConstraint.activate([
            label.centerXAnchor.constraint(equalTo: view.centerXAnchor),
            label.centerYAnchor.constraint(equalTo: view.centerYAnchor),
        ])
        self.view = view
    }

    func preparePreviewOfFile(at url: URL) async throws {
        label.stringValue = PGPFileAnalyzer.isEncryptedFile(url)
            ? NSLocalizedString("quicklook_encryption_pgp_encrypted_file", comment: "Quick Look encrypted file title")
            : NSLocalizedString("quicklook_pgp_file", comment: "Quick Look generic PGP file title")
    }
}
