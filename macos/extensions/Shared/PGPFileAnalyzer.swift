import Foundation

enum PGPFileAnalyzer {
    static func isPGPFile(_ url: URL) -> Bool {
        let ext = url.pathExtension.lowercased()
        return ["pgp", "gpg", "asc"].contains(ext)
    }

    static func isEncryptedFile(_ url: URL) -> Bool {
        guard isPGPFile(url),
              let data = try? Data(contentsOf: url, options: [.mappedIfSafe]),
              !data.isEmpty else {
            return false
        }
        if let prefix = String(data: data.prefix(96), encoding: .utf8) {
            return prefix.contains("BEGIN PGP MESSAGE")
        }
        return true
    }
}
