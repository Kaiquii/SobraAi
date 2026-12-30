import Foundation

@main
struct WidgetDataTests {
    static func main() throws {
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
        print("Contrato real do backend, privacidade, Premium, período e horário dos widgets: aprovados.")
    }
}
