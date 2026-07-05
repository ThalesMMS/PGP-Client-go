import Foundation

struct PGPFileMetadata {
    let isPGPFile: Bool
    let isEncrypted: Bool
    let isASCIIArmored: Bool
    let recipientKeyIDs: [String]
}

enum PGPFileAnalyzer {
    private static let metadataPrefixLimit = 512 * 1024

    static func isPGPFile(_ url: URL) -> Bool {
        let ext = url.pathExtension.lowercased()
        return ["pgp", "gpg", "asc"].contains(ext)
    }

    static func isEncryptedFile(_ url: URL) -> Bool {
        metadata(for: url).isEncrypted
    }

    static func metadata(for url: URL) -> PGPFileMetadata {
        guard isPGPFile(url),
              let data = readPrefix(from: url, maxBytes: metadataPrefixLimit),
              !data.isEmpty else {
            return PGPFileMetadata(isPGPFile: isPGPFile(url), isEncrypted: false, isASCIIArmored: false, recipientKeyIDs: [])
        }

        let armorPayload = asciiArmorPayload(in: data)
        let packetData = armorPayload ?? data
        let packets = openPGPPackets(in: packetData)
        let recipientKeyIDs = unique(packets.compactMap(recipientKeyID))
        let hasEncryptedPacket = packets.contains { [1, 3, 9, 18, 20].contains($0.tag) }
        let prefixText = String(data: data.prefix(128), encoding: .utf8) ?? ""

        return PGPFileMetadata(
            isPGPFile: true,
            isEncrypted: hasEncryptedPacket || prefixText.contains("BEGIN PGP MESSAGE"),
            isASCIIArmored: armorPayload != nil || prefixText.contains("-----BEGIN PGP"),
            recipientKeyIDs: recipientKeyIDs
        )
    }

    private static func readPrefix(from url: URL, maxBytes: Int) -> Data? {
        guard let handle = try? FileHandle(forReadingFrom: url) else {
            return nil
        }
        defer { try? handle.close() }
        return try? handle.read(upToCount: maxBytes)
    }

    private static func asciiArmorPayload(in data: Data) -> Data? {
        guard let text = String(data: data, encoding: .utf8),
              let begin = text.range(of: "-----BEGIN PGP MESSAGE-----"),
              let end = text.range(of: "-----END PGP MESSAGE-----"),
              begin.upperBound < end.lowerBound else {
            return nil
        }
        let body = text[begin.upperBound..<end.lowerBound]
        let base64 = body
            .split(whereSeparator: \.isNewline)
            .map { $0.trimmingCharacters(in: .whitespacesAndNewlines) }
            .filter { !$0.isEmpty && !$0.contains(":") && !$0.hasPrefix("=") }
            .joined()
        return Data(base64Encoded: base64)
    }

    private struct OpenPGPPacket {
        let tag: Int
        let body: Data
    }

    private static func openPGPPackets(in data: Data) -> [OpenPGPPacket] {
        var packets: [OpenPGPPacket] = []
        var index = 0
        while index < data.count {
            let header = data[index]
            guard header & 0x80 != 0 else {
                index += 1
                continue
            }
            index += 1

            let tag: Int
            let length: Int
            if header & 0x40 != 0 {
                tag = Int(header & 0x3f)
                guard let parsedLength = parseNewPacketLength(data, index: &index) else {
                    break
                }
                length = parsedLength
            } else {
                tag = Int((header >> 2) & 0x0f)
                guard let parsedLength = parseOldPacketLength(data, header: header, index: &index) else {
                    break
                }
                length = parsedLength
            }

            guard length >= 0, index + length <= data.count else {
                break
            }
            packets.append(OpenPGPPacket(tag: tag, body: data.subdata(in: index..<(index + length))))
            index += length
        }
        return packets
    }

    private static func parseNewPacketLength(_ data: Data, index: inout Int) -> Int? {
        guard index < data.count else {
            return nil
        }
        let first = Int(data[index])
        index += 1
        if first < 192 {
            return first
        }
        if first < 224 {
            guard index < data.count else {
                return nil
            }
            let second = Int(data[index])
            index += 1
            return ((first - 192) << 8) + second + 192
        }
        if first == 255 {
            guard index + 4 <= data.count else {
                return nil
            }
            let length = (Int(data[index]) << 24) |
                (Int(data[index + 1]) << 16) |
                (Int(data[index + 2]) << 8) |
                Int(data[index + 3])
            index += 4
            return length
        }
        return nil
    }

    private static func parseOldPacketLength(_ data: Data, header: UInt8, index: inout Int) -> Int? {
        switch header & 0x03 {
        case 0:
            guard index < data.count else {
                return nil
            }
            let length = Int(data[index])
            index += 1
            return length
        case 1:
            guard index + 2 <= data.count else {
                return nil
            }
            let length = (Int(data[index]) << 8) | Int(data[index + 1])
            index += 2
            return length
        case 2:
            guard index + 4 <= data.count else {
                return nil
            }
            let length = (Int(data[index]) << 24) |
                (Int(data[index + 1]) << 16) |
                (Int(data[index + 2]) << 8) |
                Int(data[index + 3])
            index += 4
            return length
        default:
            return data.count - index
        }
    }

    private static func recipientKeyID(from packet: OpenPGPPacket) -> String? {
        guard packet.tag == 1, packet.body.count >= 9 else {
            return nil
        }
        return packet.body.dropFirst().prefix(8).map { String(format: "%02X", $0) }.joined()
    }

    private static func unique(_ values: [String]) -> [String] {
        var seen = Set<String>()
        var result: [String] = []
        for value in values where !seen.contains(value) {
            seen.insert(value)
            result.append(value)
        }
        return result
    }
}
