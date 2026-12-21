import AppIntents
import SwiftUI
import WidgetKit

private enum WidgetSource: String, CaseIterable {
    case salary, advance, extra, va, vr

    var label: String {
        switch self {
        case .salary: return "Salário"
        case .advance: return "Adiantamento"
        case .extra: return "Renda extra"
        case .va: return "VA"
        case .vr: return "VR"
        }
    }
}

@available(iOS 17.0, *)
enum ConfigurableSource: String, AppEnum {
    case salary, advance, extra, va, vr

    static var typeDisplayRepresentation: TypeDisplayRepresentation = "Fonte de renda"
    static var caseDisplayRepresentations: [ConfigurableSource: DisplayRepresentation] = [
        .salary: "Salário", .advance: "Adiantamento", .extra: "Renda extra", .va: "VA", .vr: "VR"
    ]
}

@available(iOS 17.0, *)
struct RemainingSourceIntent: WidgetConfigurationIntent {
    static var title: LocalizedStringResource = "Restante por fonte"
    static var description = IntentDescription("Escolha a fonte de renda e a visibilidade dos valores.")

    @Parameter(title: "Fonte", default: .salary) var source: ConfigurableSource
    @Parameter(title: "Mostrar valores", default: false) var showValues: Bool
}

@available(iOS 17.0, *)
struct FinancialSummaryIntent: WidgetConfigurationIntent {
    static var title: LocalizedStringResource = "Resumo financeiro"
    @Parameter(title: "Mostrar valores", default: false) var showValues: Bool
}

private struct FinanceEntry: TimelineEntry {
    let date: Date
    let snapshot: FinanceSnapshot
    let source: WidgetSource?
    let showValues: Bool
}

private func entries(snapshot: FinanceSnapshot, source: WidgetSource?, showValues: Bool) -> [FinanceEntry] {
    let now = Date()
    let staleAt = Date(timeIntervalSince1970: Double(snapshot.updatedAt) / 1000 + 3601)
    let nextMonth = Calendar.current.dateInterval(of: .month, for: now)?.end
    let dates = ([now] + [staleAt, nextMonth].compactMap { $0 }.filter { $0 > now }).sorted()
    return dates.map { FinanceEntry(date: $0, snapshot: snapshot, source: source, showValues: showValues) }
}

@available(iOS 17.0, *)
private struct SourceProvider: AppIntentTimelineProvider {
    func placeholder(in context: Context) -> FinanceEntry {
        FinanceEntry(date: Date(), snapshot: .empty, source: .salary, showValues: false)
    }
    func snapshot(for configuration: RemainingSourceIntent, in context: Context) async -> FinanceEntry {
        FinanceEntry(date: Date(), snapshot: context.isPreview ? .empty : FinanceWidgetFiles.read(),
            source: WidgetSource(rawValue: configuration.source.rawValue), showValues: configuration.showValues)
    }
    func timeline(for configuration: RemainingSourceIntent, in context: Context) async -> Timeline<FinanceEntry> {
        Timeline(entries: entries(snapshot: FinanceWidgetFiles.read(), source: WidgetSource(rawValue: configuration.source.rawValue),
            showValues: configuration.showValues), policy: .after(Date().addingTimeInterval(1800)))
    }
}

@available(iOS 17.0, *)
private struct SummaryProvider: AppIntentTimelineProvider {
    func placeholder(in context: Context) -> FinanceEntry {
        FinanceEntry(date: Date(), snapshot: .empty, source: nil, showValues: false)
    }
    func snapshot(for configuration: FinancialSummaryIntent, in context: Context) async -> FinanceEntry {
        FinanceEntry(date: Date(), snapshot: context.isPreview ? .empty : FinanceWidgetFiles.read(), source: nil, showValues: configuration.showValues)
    }
    func timeline(for configuration: FinancialSummaryIntent, in context: Context) async -> Timeline<FinanceEntry> {
        Timeline(entries: entries(snapshot: FinanceWidgetFiles.read(), source: nil, showValues: configuration.showValues),
            policy: .after(Date().addingTimeInterval(1800)))
    }
}

private struct LegacyProvider: TimelineProvider {
    let source: WidgetSource?

    func placeholder(in context: Context) -> FinanceEntry {
        FinanceEntry(date: Date(), snapshot: .empty, source: source, showValues: false)
    }
    func getSnapshot(in context: Context, completion: @escaping (FinanceEntry) -> Void) {
        completion(FinanceEntry(date: Date(), snapshot: context.isPreview ? .empty : FinanceWidgetFiles.read(), source: source, showValues: true))
    }
    func getTimeline(in context: Context, completion: @escaping (Timeline<FinanceEntry>) -> Void) {
        completion(Timeline(entries: entries(snapshot: FinanceWidgetFiles.read(), source: source, showValues: true),
            policy: .after(Date().addingTimeInterval(1800))))
    }
}

private struct FinanceWidgetView: View {
    let entry: FinanceEntry
    @Environment(\.widgetFamily) private var family
    @Environment(\.colorScheme) private var colorScheme

    private var visible: Bool { entry.showValues && entry.snapshot.hasValues(at: entry.date) }
    private var background: Color { colorScheme == .dark ? Color(red: 0.094, green: 0.133, blue: 0.184) : Color(red: 0.957, green: 0.969, blue: 1) }

    private func amount(_ text: String) -> String {
        if visible { return text.isEmpty ? "—" : text }
        return entry.snapshot.hasValues(at: entry.date) || entry.snapshot.status == "hidden" ? "••••" : "—"
    }

    private var content: some View {
        VStack(alignment: .leading, spacing: 5) {
            HStack {
                Text("SobraAí").font(.caption.bold()).foregroundColor(.blue)
                Spacer()
                Text(entry.snapshot.isCurrent(at: entry.date) ? String(format: "%02d/%04d", entry.snapshot.month, entry.snapshot.year) : "Mês atual")
                    .font(.caption2).foregroundColor(.secondary)
            }
            if let source = entry.source {
                Text("Restante · \(source.label)").font(.caption)
                Spacer(minLength: 0)
                let value = entry.snapshot.sources.first { $0.id == source.rawValue }
                Text(amount(value?.remaining ?? "")).font(.system(size: 28, weight: .bold))
                    .foregroundColor(visible && value?.negative == true ? .red : .blue)
                    .minimumScaleFactor(0.5).lineLimit(1).privacySensitive()
                Spacer(minLength: 0)
            } else {
                Text("Total disponível").font(.caption)
                Text(amount(entry.snapshot.available)).font(.system(size: family == .systemLarge ? 30 : 24, weight: .bold))
                    .foregroundColor(visible && entry.snapshot.availableNegative ? .red : .blue)
                    .minimumScaleFactor(0.5).lineLimit(1).privacySensitive()
                if visible && !entry.snapshot.excludedBenefits.isEmpty {
                    Text(entry.snapshot.excludedBenefits).font(.system(size: 10)).foregroundColor(.secondary)
                }
                if family == .systemLarge {
                    Text("Recebido \(amount(entry.snapshot.income)) · Gasto \(amount(entry.snapshot.expense))")
                        .font(.caption2).privacySensitive()
                    Spacer(minLength: 0)
                    ForEach(WidgetSource.allCases, id: \.rawValue) { source in
                        HStack {
                            Text(source.label)
                            Spacer()
                            let value = entry.snapshot.sources.first { $0.id == source.rawValue }
                            Text(amount(value?.remaining ?? ""))
                                .foregroundColor(visible && value?.negative == true ? .red : .primary)
                                .privacySensitive()
                        }.font(.caption)
                    }
                    Spacer(minLength: 0)
                } else {
                    LazyVGrid(columns: [GridItem(.flexible(), alignment: .leading), GridItem(.flexible(), alignment: .leading)], alignment: .leading, spacing: 3) {
                        ForEach(WidgetSource.allCases, id: \.rawValue) { source in
                            let value = entry.snapshot.sources.first { $0.id == source.rawValue }
                            Text("\(source.label): \(amount(value?.remaining ?? ""))")
                                .font(.system(size: 10)).lineLimit(1).minimumScaleFactor(0.6).privacySensitive()
                        }
                    }
                }
            }
            Text(entry.snapshot.statusText(at: entry.date, showValues: entry.showValues))
                .font(.system(size: 9)).foregroundColor(.secondary).lineLimit(2)
        }
        .widgetURL(URL(string: "sobraai://home"))
    }

    var body: some View {
        if #available(iOS 17.0, *) {
            content.containerBackground(background, for: .widget)
        } else {
            content.padding(16).background(background)
        }
    }
}

@available(iOS 17.0, *)
private struct RemainingSourceWidget: Widget {
    var body: some WidgetConfiguration {
        AppIntentConfiguration(kind: "sobraai.remaining", intent: RemainingSourceIntent.self, provider: SourceProvider()) { FinanceWidgetView(entry: $0) }
            .configurationDisplayName("Restante por fonte")
            .description("Consulte o restante de salário, adiantamento, renda extra, VA ou VR.")
            .supportedFamilies([.systemSmall, .systemMedium])
    }
}

@available(iOS 17.0, *)
private struct FinancialSummaryWidget: Widget {
    var body: some WidgetConfiguration {
        AppIntentConfiguration(kind: "sobraai.summary", intent: FinancialSummaryIntent.self, provider: SummaryProvider()) { FinanceWidgetView(entry: $0) }
            .configurationDisplayName("Resumo financeiro")
            .description("Total disponível e restante por fonte no mês atual.")
            .supportedFamilies([.systemMedium, .systemLarge])
    }
}

private struct LegacyFinanceWidget: Widget {
    let source: WidgetSource?
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: source.map { "sobraai.remaining.\($0.rawValue)" } ?? "sobraai.summary", provider: LegacyProvider(source: source)) { FinanceWidgetView(entry: $0) }
            .configurationDisplayName(source.map { "Restante · \($0.label)" } ?? "Resumo financeiro")
            .description("Valores do mês atual. Toque para abrir e atualizar o SobraAí.")
            .supportedFamilies(source == nil ? [.systemMedium, .systemLarge] : [.systemSmall, .systemMedium])
    }
}

private struct LegacySourceWidgets: WidgetBundle {
    var body: some Widget {
        LegacyFinanceWidget(source: .salary)
        LegacyFinanceWidget(source: .advance)
        LegacyFinanceWidget(source: .extra)
        LegacyFinanceWidget(source: .va)
        LegacyFinanceWidget(source: .vr)
    }
}

@main
struct SobraAiWidgets: WidgetBundle {
    var body: some Widget {
        if #available(iOS 17.0, *) {
            return WidgetBundleBuilder.buildBlock(RemainingSourceWidget(), FinancialSummaryWidget())
        } else {
            return WidgetBundleBuilder.buildBlock(LegacySourceWidgets().body, LegacyFinanceWidget(source: nil))
        }
    }
}
