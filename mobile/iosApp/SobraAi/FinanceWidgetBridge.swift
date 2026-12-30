import Foundation
import WidgetKit

final class FinanceWidgetBridge {
    private var observer: NSObjectProtocol?
    private var authorizationObserver: NSObjectProtocol?

    init() {
        authorizationObserver = NotificationCenter.default.addObserver(forName: Notification.Name("SobraAiWidgetAuthorization"),
            object: nil, queue: .main) { notification in
                FinanceWidgetSync.authorizationChanged(notification.object as? String)
            }
        observer = NotificationCenter.default.addObserver(forName: Notification.Name("SobraAiWidgetSnapshot"),
            object: nil, queue: .main) { notification in
            guard let text = notification.object as? String else { return }
            do {
                FinanceWidgetSync.defaults?.set(UUID().uuidString, forKey: "widget.snapshotRevision")
                FinanceWidgetSync.defaults?.synchronize()
                try FinanceWidgetFiles.write(text)
                WidgetCenter.shared.reloadAllTimelines()
            } catch {
                if let url = FinanceWidgetFiles.snapshotURL { try? FileManager.default.removeItem(at: url) }
                WidgetCenter.shared.reloadAllTimelines()
            }
        }
    }

    deinit {
        if let observer { NotificationCenter.default.removeObserver(observer) }
        if let authorizationObserver { NotificationCenter.default.removeObserver(authorizationObserver) }
    }
}
