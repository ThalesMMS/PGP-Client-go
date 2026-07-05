import AppKit
import QuickLookThumbnailing

final class ThumbnailProvider: QLThumbnailProvider {
    override func provideThumbnail(for request: QLFileThumbnailRequest, _ handler: @escaping (QLThumbnailReply?, Error?) -> Void) {
        guard PGPFileAnalyzer.isEncryptedFile(request.fileURL) else {
            handler(nil, nil)
            return
        }
        let reply = QLThumbnailReply(contextSize: request.maximumSize) {
            NSColor.systemOrange.setFill()
            NSBezierPath(rect: NSRect(origin: .zero, size: request.maximumSize)).fill()
            let description = NSLocalizedString("thumbnail.encrypted_accessibility", comment: "Thumbnail lock icon accessibility description")
            let image = NSImage(systemSymbolName: "lock.fill", accessibilityDescription: description)
            image?.draw(in: NSRect(x: request.maximumSize.width * 0.25, y: request.maximumSize.height * 0.25, width: request.maximumSize.width * 0.5, height: request.maximumSize.height * 0.5))
            return true
        }
        handler(reply, nil)
    }
}
