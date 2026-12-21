import Foundation
import WidgetKit

final class FinanceWidgetBridge {
    private var observer: NSObjectProtocol?

    init() {
        observer = NotificationCenter.default.addObserver(forName: Notification.Name("SobraAiWidgetSnapshot"),
            object: nil, queue: .main) { notification in
            guard let text = notification.object as? String else { return }
            do {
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
    }
}
