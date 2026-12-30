import Foundation

actor WidgetAuthorizationQueue {
    private var previous: Task<Void, Never>?

    func enqueue(_ operation: @escaping @Sendable () async -> Void) -> Task<Void, Never> {
        let prior = previous
        let next = Task {
            await prior?.value
            await operation()
        }
        previous = next
        return next
    }
}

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
            guard isCurrent(at: date), let data = categoryData else { return "Atualização pendente" }
            if data.status == "premium_required" { return "Disponível no Premium" }
            if data.status == "checking" { return "Conferindo acesso…" }
            if !["ready", "stale"].contains(data.status) { return "Atualização pendente" }
            if !showValues { return "" }

            if data.items.isEmpty { return "Sem gastos neste mês" }
            return updatedText(data.updatedAt, at: date)
        }
        if !hasValues(at: date) { return "Atualização pendente" }
        if !showValues { return "" }
        return updatedText(updatedAt, at: date)
    }
    private func updatedText(_ timestamp: Int64, at date: Date) -> String {
        guard timestamp > 0 else { return "Atualização pendente" }
        let updated = Date(timeIntervalSince1970: Double(timestamp) / 1000)
        let formatter = DateFormatter()
        formatter.locale = Locale(identifier: "pt_BR")
        formatter.dateFormat = Calendar.current.isDate(updated, inSameDayAs: date) ? "HH:mm" : "dd/MM HH:mm"
        return "Atualizado às " + formatter.string(from: updated)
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

import Security
import CryptoKit
import WidgetKit

private struct WidgetCredential: Codable {
    let token: String
    let owner: String
    let registeredAt: Date
}
private struct WidgetCredentialState: Codable {
    var active: WidgetCredential?
    var revoked: [String] = []
}
private enum WidgetCredentialVault {
    static func query() throws -> [String: Any] {
        guard let group = Bundle.main.object(forInfoDictionaryKey: "WidgetKeychainGroup") as? String, !group.isEmpty else {
            throw NSError(domain: "WidgetSync", code: 1)
        }
        return [kSecClass as String: kSecClassGenericPassword, kSecAttrService as String: "br.com.sobraai.widget-sync",
            kSecAttrAccount as String: "credentials", kSecAttrAccessGroup as String: group]
    }
    static func read() throws -> WidgetCredentialState {
        var request = try query()
        request[kSecReturnData as String] = true
        request[kSecMatchLimit as String] = kSecMatchLimitOne
        var result: CFTypeRef?
        let status = SecItemCopyMatching(request as CFDictionary, &result)
        if status == errSecItemNotFound { return WidgetCredentialState() }
        guard status == errSecSuccess, let data = result as? Data else { throw NSError(domain: "WidgetSync", code: Int(status)) }
        return try JSONDecoder().decode(WidgetCredentialState.self, from: data)
    }
    static func write(_ state: WidgetCredentialState) throws {
        let request = try query()
        let data = try JSONEncoder().encode(state)
        let result = SecItemUpdate(request as CFDictionary, [kSecValueData as String: data] as CFDictionary)
        if result == errSecItemNotFound {
            var insertion = request
            insertion[kSecValueData as String] = data
            insertion[kSecAttrAccessible as String] = kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
            guard SecItemAdd(insertion as CFDictionary, nil) == errSecSuccess else { throw NSError(domain: "WidgetSync", code: 2) }
        } else if result != errSecSuccess { throw NSError(domain: "WidgetSync", code: Int(result)) }
    }
}
private final class WidgetNetworkDelegate: NSObject, URLSessionTaskDelegate {
    func urlSession(_ session: URLSession, task: URLSessionTask, willPerformHTTPRedirection response: HTTPURLResponse,
        newRequest request: URLRequest, completionHandler: @escaping (URLRequest?) -> Void) { completionHandler(nil) }
}

actor FinanceWidgetSync {
    static let shared = FinanceWidgetSync()
    private static let authorizationQueue = WidgetAuthorizationQueue()
    static var remotePushEnabled: Bool {
        (Bundle.main.object(forInfoDictionaryKey: "WidgetRemotePushEnabled") as? String)?.uppercased() == "YES"
    }
    private var inFlight: Task<Bool, Never>?
    private let network = URLSession(configuration: .ephemeral, delegate: WidgetNetworkDelegate(), delegateQueue: nil)
    static var defaults: UserDefaults? {
        guard let group = Bundle.main.object(forInfoDictionaryKey: "WidgetAppGroup") as? String else { return nil }
        return UserDefaults(suiteName: group)
    }
    static func authorizationChanged(_ token: String?) {
        let revision = UUID().uuidString
        defaults?.set(revision, forKey: "widget.accessRevision")
        if token == nil { defaults?.set(false, forKey: "widget.allowed") }
        defaults?.synchronize()
        Task {
            let operation = await authorizationQueue.enqueue { await shared.authorize(token, revision: revision) }
            await operation.value
        }
    }
    private func request(_ method: String, path: String, token: String, body: [String: String]? = nil) async throws -> (Data, Int) {
        guard let raw = Bundle.main.object(forInfoDictionaryKey: "ApiBaseURL") as? String,
              let base = URL(string: raw), base.scheme == "https", base.host != nil, base.user == nil, base.password == nil,
              base.query == nil, base.fragment == nil else { throw NSError(domain: "WidgetSync", code: 3) }
        let url = URL(string: raw.trimmingCharacters(in: CharacterSet(charactersIn: "/")) + "/api/" + path)!
        var request = URLRequest(url: url, cachePolicy: .reloadIgnoringLocalCacheData, timeoutInterval: 15)
        request.httpMethod = method
        request.setValue(token, forHTTPHeaderField: "Authorization")
        request.setValue("application/json", forHTTPHeaderField: "Accept")
        if let body { request.httpBody = try JSONEncoder().encode(body); request.setValue("application/json", forHTTPHeaderField: "Content-Type") }
        let (data, response) = try await network.data(for: request)
        return (data, (response as? HTTPURLResponse)?.statusCode ?? 0)
    }
    private func authorize(_ token: String?, revision: String) async {
        guard Self.defaults?.string(forKey: "widget.accessRevision") == revision else { return }
        do {
            var state = try WidgetCredentialVault.read()
            let owner = token.map { SHA256.hash(data: Data($0.utf8)).map { String(format: "%02x", $0) }.joined() }
            if let active = state.active, token == nil || active.owner != owner {
                state.revoked.append(active.token); state.active = nil
                try WidgetCredentialVault.write(state)
            }
            await drainRevoked()
            guard let token, Self.defaults?.string(forKey: "widget.accessRevision") == revision else { return }
            state = try WidgetCredentialVault.read()
            if let active = state.active, active.owner == owner, Self.defaults?.bool(forKey: "widget.allowed") == true,
               Date().timeIntervalSince(active.registeredAt) < 86400 {
                Self.defaults?.set(true, forKey: "widget.allowed"); return
            }
            let defaults = Self.defaults
            let installation = defaults?.string(forKey: "widget.installation") ?? UUID().uuidString
            defaults?.set(installation, forKey: "widget.installation")
            let platform: String
            if #available(iOS 26.0, *) { platform = "ios_widget" } else { platform = "ios" }
            let (data, code) = try await request("PUT", path: "widgets/device", token: "Bearer " + token,
                body: ["installation_id": installation, "platform": platform,
                    "push_token": Self.remotePushEnabled ? (defaults?.string(forKey: "widget.push") ?? "") : "", "push_environment": pushEnvironment])
            guard code == 200 else { return }
            struct Grant: Decodable { let widget_token: String }
            let grant = try JSONDecoder().decode(Grant.self, from: data)
            state = try WidgetCredentialVault.read()
            if Self.defaults?.string(forKey: "widget.accessRevision") != revision {
                state.revoked.append(grant.widget_token)
            } else {
                state.active = WidgetCredential(token: grant.widget_token, owner: owner!, registeredAt: Date())
                Self.defaults?.set(true, forKey: "widget.allowed")
            }
            try WidgetCredentialVault.write(state)
            if await refresh() { WidgetCenter.shared.reloadAllTimelines() }
        } catch { }
    }
    private var pushEnvironment: String {
        #if DEBUG
        return "sandbox"
        #else
        return "production"
        #endif
    }
    private func drainRevoked() async {
        guard let tokens = try? WidgetCredentialVault.read().revoked else { return }
        for token in tokens {
            guard let (_, code) = try? await request("DELETE", path: "widgets/data/device", token: "Widget " + token),
                  code == 200 || code == 401 else { continue }
            if var current = try? WidgetCredentialVault.read() {
                current.revoked.removeAll { $0 == token }; try? WidgetCredentialVault.write(current)
            }
        }
    }
    func updatePush(_ receivedToken: String) async {
        let token = Self.remotePushEnabled ? receivedToken : ""
        Self.defaults?.set(token, forKey: "widget.push")
        guard let active = try? WidgetCredentialVault.read().active else { return }
        _ = try? await request("PUT", path: "widgets/data/push", token: "Widget " + active.token,
            body: ["push_token": token, "push_environment": pushEnvironment])
    }
    func refresh() async -> Bool {
        if let inFlight { return await inFlight.value }
        let task = Task { await self.performRefresh() }
        inFlight = task
        let result = await withTaskCancellationHandler(operation: { await task.value }, onCancel: { task.cancel() })
        inFlight = nil
        return result
    }
    private func performRefresh() async -> Bool {
        await drainRevoked()
        guard Self.defaults?.bool(forKey: "widget.allowed") == true,
              let active = try? WidgetCredentialVault.read().active else { return false }
        let accessRevision = Self.defaults?.string(forKey: "widget.accessRevision")
        let snapshotRevision = Self.defaults?.string(forKey: "widget.snapshotRevision")
        let date = Date()
        let parts = Calendar.current.dateComponents([.month, .year], from: date)
        do {
            if let push = Self.defaults?.string(forKey: "widget.push"), !push.isEmpty { await updatePush(push) }
            let (data, code) = try await request("GET", path: "widgets/data/snapshot?month=\(parts.month!)&year=\(parts.year!)", token: "Widget " + active.token)
            guard Self.defaults?.string(forKey: "widget.accessRevision") == accessRevision,
                  Self.defaults?.bool(forKey: "widget.allowed") == true,
                  (try? WidgetCredentialVault.read().active?.token) == active.token else { return false }
            if code == 401 || code == 403 {
                Self.defaults?.set(false, forKey: "widget.allowed")
                try FinanceWidgetFiles.write(String(data: JSONEncoder().encode(FinanceSnapshot.empty), encoding: .utf8)!)
                WidgetCenter.shared.reloadAllTimelines()
                return false
            }
            guard code == 200 else { return false }
            let snapshot = try JSONDecoder().decode(FinanceSnapshot.self, from: data)
            guard snapshot.version == 1, snapshot.status == "ready", snapshot.isCurrent(at: date) else { return false }
            guard Self.defaults?.string(forKey: "widget.snapshotRevision") == snapshotRevision else { return true }
            try FinanceWidgetFiles.write(String(data: data, encoding: .utf8)!)
            return true
        } catch { return false }
    }
}
