import Foundation

struct FinanceSourceValue: Codable {
    let id: String
    let label: String
    let remaining: String
    let negative: Bool
}

struct FinanceCategoryValue: Codable, Identifiable {
    let id: Int
    let name: String
    let amount: String
    let negative: Bool
}

struct FinanceCategories: Codable {
    let status: String
    let updatedAt: Int64
    let items: [FinanceCategoryValue]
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
    let categoryData: FinanceCategories?

    static let empty = FinanceSnapshot(version: 1, status: "signed_out", month: 0, year: 0,
        updatedAt: 0, available: "", availableNegative: false, income: "", expense: "",
        excludedBenefits: "", sources: [], categoryData: nil)

    static var preview: FinanceSnapshot {
        let now = Date()
        let parts = Calendar.current.dateComponents([.month, .year], from: now)
        let timestamp = Int64(now.timeIntervalSince1970 * 1000)
        return FinanceSnapshot(version: 1, status: "ready", month: parts.month ?? 1, year: parts.year ?? 2026,
            updatedAt: timestamp, available: "R$ 2.450,00", availableNegative: false,
            income: "R$ 5.800,00", expense: "R$ 3.350,00", excludedBenefits: "",
            sources: [FinanceSourceValue(id: "salary", label: "Salário", remaining: "R$ 1.380,00", negative: false),
                FinanceSourceValue(id: "advance", label: "Adiantamento", remaining: "R$ 420,00", negative: false),
                FinanceSourceValue(id: "extra", label: "Renda extra", remaining: "R$ 150,00", negative: false),
                FinanceSourceValue(id: "va", label: "VA", remaining: "R$ 320,00", negative: false),
                FinanceSourceValue(id: "vr", label: "VR", remaining: "R$ 180,00", negative: false)],
            categoryData: FinanceCategories(status: "ready", updatedAt: timestamp, items: [
                FinanceCategoryValue(id: 1, name: "Alimentação", amount: "R$ 850,00", negative: false),
                FinanceCategoryValue(id: 2, name: "Transporte", amount: "R$ 420,00", negative: false),
                FinanceCategoryValue(id: 3, name: "Lazer", amount: "R$ 280,00", negative: false)]))
    }

    func isCurrent(at date: Date) -> Bool {
        let parts = Calendar.current.dateComponents([.month, .year], from: date)
        return month == parts.month && year == parts.year
    }

    func hasValues(at date: Date) -> Bool {
        isCurrent(at: date) && ["ready", "stale"].contains(status)
    }

    func statusText(at date: Date, showValues: Bool, categories: Bool = false) -> String {
        if status == "signed_out" { return "Entre no SobraAí" }
        if status == "hidden" { return "Valores ocultos no app" }
        if categories {
            guard isCurrent(at: date), let data = categoryData else { return "Abra para atualizar" }
            if data.status == "premium_required" { return "Disponível no Premium" }
            if data.status == "checking" { return "Conferindo acesso…" }
            if !["ready", "stale"].contains(data.status) { return "Abra para atualizar" }
            if !showValues { return "" }
            if data.status == "stale" || date.timeIntervalSince1970 - Double(data.updatedAt) / 1000 > 3600 { return "Dados antigos · abra o app" }
            if data.items.isEmpty { return "Sem gastos neste mês" }
            return ""
        }
        if !hasValues(at: date) { return "Abra para atualizar" }
        if !showValues { return "" }
        if status == "stale" || date.timeIntervalSince1970 - Double(updatedAt) / 1000 > 3600 { return "Dados antigos · abra o app" }
        return ""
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
