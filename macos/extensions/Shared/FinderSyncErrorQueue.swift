import Foundation

enum FinderSyncErrorQueue {
    private static let maxPendingErrors = 20

    @discardableResult
    static func enqueue(title: String, message: String) -> Bool {
        guard let defaults = UserDefaults(suiteName: SharedConfiguration.appGroupIdentifier) else {
            return false
        }

        var pendingErrors = defaults.array(forKey: SharedConfiguration.finderSyncErrorsKey) as? [[String: Any]] ?? []
        pendingErrors.append([
            "id": UUID().uuidString,
            "title": title,
            "message": message,
            "createdAt": Date().timeIntervalSince1970
        ])
        defaults.set(Array(pendingErrors.suffix(maxPendingErrors)), forKey: SharedConfiguration.finderSyncErrorsKey)
        return defaults.synchronize()
    }
}
