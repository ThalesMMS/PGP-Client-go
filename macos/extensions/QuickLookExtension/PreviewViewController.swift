import Cocoa
import Quartz

final class PreviewViewController: NSViewController, QLPreviewingController {
    private let contentStack = NSStackView()

    override func loadView() {
        let root = NSView(frame: NSRect(x: 0, y: 0, width: 520, height: 360))
        contentStack.orientation = .vertical
        contentStack.alignment = .leading
        contentStack.spacing = 14
        contentStack.edgeInsets = NSEdgeInsets(top: 20, left: 24, bottom: 20, right: 24)
        contentStack.translatesAutoresizingMaskIntoConstraints = false
        root.addSubview(contentStack)
        NSLayoutConstraint.activate([
            contentStack.leadingAnchor.constraint(equalTo: root.leadingAnchor),
            contentStack.trailingAnchor.constraint(equalTo: root.trailingAnchor),
            contentStack.topAnchor.constraint(equalTo: root.topAnchor),
            contentStack.bottomAnchor.constraint(lessThanOrEqualTo: root.bottomAnchor),
        ])
        view = root
    }

    func preparePreviewOfFile(at url: URL) async throws {
        renderPreview(for: url, metadata: Self.metadata(for: url))
    }

    private func renderPreview(for url: URL, metadata: PreviewMetadata) {
        clearPreview()

        let titleKey = metadata.encrypted ? "quicklook_encryption_pgp_encrypted_file" : "quicklook_pgp_file"
        contentStack.addArrangedSubview(header(title: localized(titleKey), subtitle: url.lastPathComponent))
        contentStack.addArrangedSubview(separator())

        addSection(localized("quicklook_encryption_information_section"), rows: [
            (localized("quicklook_algorithm_label"), metadata.format),
        ])
        addSection(localized("quicklook_recipients_section"), rows: recipientRows(for: metadata))

        var fileRows = [
            (localized("quicklook_file_size_label"), metadata.fileSize),
            (localized("quicklook_original_name_label"), url.lastPathComponent),
        ]
        if let creationDate = metadata.creationDate {
            fileRows.append((localized("quicklook_created_label"), creationDate))
        }
        addSection(localized("quicklook_file_information_section"), rows: fileRows)

        if metadata.encrypted {
            let guidance = textLabel(localized("quicklook_open_in_app_to_decrypt"), font: .systemFont(ofSize: 12), color: .secondaryLabelColor)
            contentStack.addArrangedSubview(guidance)
        }
    }

    private func clearPreview() {
        for subview in contentStack.arrangedSubviews {
            contentStack.removeArrangedSubview(subview)
            subview.removeFromSuperview()
        }
    }

    private func header(title: String, subtitle: String) -> NSView {
        let stack = NSStackView()
        stack.orientation = .vertical
        stack.alignment = .leading
        stack.spacing = 4
        stack.addArrangedSubview(textLabel(title, font: .systemFont(ofSize: 20, weight: .semibold)))
        stack.addArrangedSubview(textLabel(subtitle, font: .systemFont(ofSize: 13), color: .secondaryLabelColor))
        return stack
    }

    private func addSection(_ title: String, rows: [(String, String)]) {
        let stack = NSStackView()
        stack.orientation = .vertical
        stack.alignment = .leading
        stack.spacing = 6
        stack.addArrangedSubview(textLabel(title, font: .systemFont(ofSize: 13, weight: .semibold)))
        for row in rows {
            stack.addArrangedSubview(rowView(label: row.0, value: row.1))
        }
        contentStack.addArrangedSubview(stack)
    }

    private func rowView(label: String, value: String) -> NSView {
        let stack = NSStackView()
        stack.orientation = .horizontal
        stack.alignment = .firstBaseline
        stack.spacing = 8
        if !label.isEmpty {
            let labelView = textLabel(label + ":", font: .systemFont(ofSize: 12, weight: .medium), color: .secondaryLabelColor)
            labelView.widthAnchor.constraint(greaterThanOrEqualToConstant: 128).isActive = true
            stack.addArrangedSubview(labelView)
        }
        stack.addArrangedSubview(textLabel(value, font: .monospacedSystemFont(ofSize: 12, weight: .regular)))
        return stack
    }

    private func separator() -> NSView {
        let line = NSBox()
        line.boxType = .separator
        return line
    }

    private func textLabel(_ text: String, font: NSFont, color: NSColor = .labelColor) -> NSTextField {
        let label = NSTextField(wrappingLabelWithString: text)
        label.font = font
        label.textColor = color
        return label
    }

    private static func metadata(for url: URL) -> PreviewMetadata {
        let values = try? url.resourceValues(forKeys: [.fileSizeKey, .creationDateKey])
        let formatter = ByteCountFormatter()
        formatter.countStyle = .file
        let byteCount = Int64(values?.fileSize ?? 0)
        let analyzed = PGPFileAnalyzer.metadata(for: url)
        return PreviewMetadata(
            encrypted: analyzed.isEncrypted,
            format: formatDescription(for: analyzed),
            recipientKeyIDs: analyzed.recipientKeyIDs,
            fileSize: formatter.string(fromByteCount: byteCount),
            creationDate: values?.creationDate.map { DateFormatter.localizedString(from: $0, dateStyle: .medium, timeStyle: .short) }
        )
    }

    private func recipientRows(for metadata: PreviewMetadata) -> [(String, String)] {
        if metadata.recipientKeyIDs.isEmpty {
            return [("", localized("quicklook_no_recipient_information"))]
        }
        return metadata.recipientKeyIDs.map { ("", Self.formatKeyID($0)) }
    }

    private static func formatDescription(for metadata: PGPFileMetadata) -> String {
        if metadata.isASCIIArmored {
            return NSLocalizedString("quicklook_format_ascii_armored", comment: "Quick Look ASCII-armored OpenPGP format")
        }
        if metadata.isPGPFile {
            return NSLocalizedString("quicklook_format_binary", comment: "Quick Look binary OpenPGP format")
        }
        return NSLocalizedString("quicklook_format_openpgp", comment: "Quick Look generic OpenPGP format")
    }

    private static func formatKeyID(_ keyID: String) -> String {
        let compact = keyID.replacingOccurrences(of: " ", with: "").uppercased()
        var groups: [String] = []
        var index = compact.startIndex
        while index < compact.endIndex {
            let next = compact.index(index, offsetBy: 4, limitedBy: compact.endIndex) ?? compact.endIndex
            groups.append(String(compact[index..<next]))
            index = next
        }
        return groups.joined(separator: " ")
    }

    private func localized(_ key: String) -> String {
        NSLocalizedString(key, comment: "")
    }
}

private struct PreviewMetadata {
    let encrypted: Bool
    let format: String
    let recipientKeyIDs: [String]
    let fileSize: String
    let creationDate: String?
}
