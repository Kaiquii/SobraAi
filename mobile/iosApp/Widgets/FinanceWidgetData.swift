import Foundation

struct FinanceSourceValue: Codable {
    let id: String
    let label: String
    let remaining: String
    let negative: Bool
}

struct FinanceSnapshot: Codable {
    let version: Int
    let status: String
    let month: Int
    let year: Int
    let updatedAt: Int64
    let available: String
    let availableNegative: Bool
    let income: String
    let expense: String
    let excludedBenefits: String
    let sources: [FinanceSourceValue]

    static let empty = FinanceSnapshot(version: 1, status: "signed_out", month: 0, year: 0,
        updatedAt: 0, available: "", availableNegative: false, income: "", expense: "",
        excludedBenefits: "", sources: [])

    func isCurrent(at date: Date) -> Bool {
        let parts = Calendar.current.dateComponents([.month, .year], from: date)
        return month == parts.month && year == parts.year
    }

    func hasValues(at date: Date) -> Bool {
        isCurrent(at: date) && ["ready", "stale"].contains(status)
    }

    func statusText(at date: Date, showValues: Bool) -> String {
        if status == "signed_out" { return "Entre no SobraAí para visualizar" }
        if status == "hidden" { return "Valores ocultos no aplicativo" }
        if !hasValues(at: date) { return "Abra o SobraAí para atualizar" }
        let formatter = DateFormatter()
        formatter.locale = Locale(identifier: "pt_BR")
        formatter.dateFormat = "dd/MM HH:mm"
        let updated = Date(timeIntervalSince1970: Double(updatedAt) / 1000)
        let time = formatter.string(from: updated)
        if !showValues { return "Valores ocultos · \(time)" }
        if status == "stale" || date.timeIntervalSince(updated) > 3600 {
            return "Dados de \(time) · abra para atualizar"
        }
        return "Atualizado em \(time)"
    }
}

enum FinanceWidgetFiles {
    static var snapshotURL: URL? {
        guard let group = Bundle.main.object(forInfoDictionaryKey: "WidgetAppGroup") as? String,
              !group.isEmpty,
              let container = FileManager.default.containerURL(forSecurityApplicationGroupIdentifier: group) else { return nil }
        return container.appendingPathComponent("Library/Caches", isDirectory: true)
            .appendingPathComponent("finance-widget.json")
    }

    static func read() -> FinanceSnapshot {
        guard let url = snapshotURL, let data = try? Data(contentsOf: url),
              let snapshot = try? JSONDecoder().decode(FinanceSnapshot.self, from: data),
              snapshot.version == 1 else { return .empty }
        return snapshot
    }

    static func write(_ text: String) throws {
        guard var url = snapshotURL, let data = text.data(using: .utf8) else {
            throw CocoaError(.fileWriteNoPermission)
        }
        _ = try JSONDecoder().decode(FinanceSnapshot.self, from: data)
        try FileManager.default.createDirectory(at: url.deletingLastPathComponent(), withIntermediateDirectories: true)
        try data.write(to: url, options: [.atomic, .completeFileProtectionUntilFirstUserAuthentication])
        var resources = URLResourceValues()
        resources.isExcludedFromBackup = true
        try url.setResourceValues(resources)
    }
}
