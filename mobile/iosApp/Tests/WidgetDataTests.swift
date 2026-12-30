import Foundation

@main
struct WidgetDataTests {
    static func main() async throws {
        let data = try Data(contentsOf: URL(fileURLWithPath: CommandLine.arguments[1]))
        let snapshot = try JSONDecoder().decode(FinanceSnapshot.self, from: data)
        let confirmed = Date(timeIntervalSince1970: Double(snapshot.updatedAt) / 1000)
        precondition(snapshot.version == 1 && snapshot.status == "ready")
        precondition(snapshot.available == "R$ 100,00")
        precondition(snapshot.sources.count == 5)
        precondition(snapshot.sources.first?.remaining == "R$ 100,00")
        precondition(snapshot.categoryData?.status == "premium_required")
        precondition(snapshot.hasValues(at: confirmed))
        precondition(snapshot.statusText(at: confirmed, showValues: true).hasPrefix("Atualizado às "))
        precondition(snapshot.statusText(at: confirmed.addingTimeInterval(7200), showValues: true).hasPrefix("Atualizado às "))
        precondition(snapshot.statusText(at: confirmed, showValues: false).isEmpty)
        precondition(snapshot.statusText(at: confirmed, showValues: true, categories: true) == "Disponível no Premium")
        precondition(!snapshot.hasValues(at: Calendar.current.date(byAdding: .month, value: 1, to: confirmed)!))
        precondition(FinanceSnapshot.empty.statusText(at: confirmed, showValues: true) == "Entre no SobraAí")
        let roundTrip = try JSONDecoder().decode(FinanceSnapshot.self, from: JSONEncoder().encode(snapshot))
        precondition(roundTrip.available == snapshot.available && roundTrip.updatedAt == snapshot.updatedAt)
        let queue = WidgetAuthorizationQueue()
        let probe = WidgetAuthorizationProbe()
        let started = WidgetTestSignal()
        let release = WidgetTestSignal()
        let first = await queue.enqueue {
            await probe.begin("registro inicial")
            await started.open()
            await release.wait()
            await probe.end()
        }
        await started.wait()
        let second = await queue.enqueue {
            await probe.begin("revogação antiga")
            await probe.end()
        }
        let third = await queue.enqueue {
            await probe.begin("registro atual")
            await probe.end()
        }
        for _ in 0..<100 { await Task.yield() }
        await release.open()
        await first.value
        await second.value
        await third.value
        let result = await probe.result()
        precondition(result.0 == 1)
        precondition(result.1 == ["registro inicial", "revogação antiga", "registro atual"])
        print("Contrato real do backend, privacidade, Premium, período e horário dos widgets: aprovados.")
        print("Autorizações concorrentes serializadas sem ultrapassar a revogação anterior: aprovado.")
    }
}

private actor WidgetTestSignal {
    private var opened = false
    private var waiting: [CheckedContinuation<Void, Never>] = []

    func wait() async {
        if opened { return }
        await withCheckedContinuation { waiting.append($0) }
    }

    func open() {
        opened = true
        let pending = waiting
        waiting.removeAll()
        for continuation in pending { continuation.resume() }
    }
}

private actor WidgetAuthorizationProbe {
    private var active = 0
    private var maximum = 0
    private var events: [String] = []

    func begin(_ event: String) {
        active += 1
        maximum = max(maximum, active)
        events.append(event)
    }

    func end() { active -= 1 }
    func result() -> (Int, [String]) { (maximum, events) }
}
