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
    @Parameter(title: "Fonte", default: .salary) var source: ConfigurableSource
    @Parameter(title: "Mostrar valores", default: false) var showValues: Bool
}

@available(iOS 17.0, *)
struct FinancialSummaryIntent: WidgetConfigurationIntent {
    static var title: LocalizedStringResource = "Visibilidade dos valores"
    @Parameter(title: "Mostrar valores", default: false) var showValues: Bool
}

private enum FinanceWidgetKind { case balances, categories, summary, source }

private struct FinanceEntry: TimelineEntry {
    let date: Date
    let snapshot: FinanceSnapshot
    let kind: FinanceWidgetKind
    let source: WidgetSource?
    let showValues: Bool
}

private func entries(snapshot: FinanceSnapshot, kind: FinanceWidgetKind, source: WidgetSource? = nil, showValues: Bool) -> [FinanceEntry] {
    let now = Date()
    let timestamps = [snapshot.updatedAt, snapshot.categoryData?.updatedAt ?? 0]
    let staleDates = timestamps.map { Date(timeIntervalSince1970: Double($0) / 1000 + 3601) }
    let nextMonth = Calendar.current.dateInterval(of: .month, for: now)?.end
    let dates = ([now] + staleDates + [nextMonth].compactMap { $0 }).filter { $0 >= now }.sorted()
    return dates.map { FinanceEntry(date: $0, snapshot: snapshot, kind: kind, source: source, showValues: showValues) }
}

@available(iOS 17.0, *)
private struct SourceProvider: AppIntentTimelineProvider {
    func placeholder(in context: Context) -> FinanceEntry {
        FinanceEntry(date: Date(), snapshot: .empty, kind: .source, source: .salary, showValues: false)
    }
    func snapshot(for configuration: RemainingSourceIntent, in context: Context) async -> FinanceEntry {
        FinanceEntry(date: Date(), snapshot: context.isPreview ? .empty : FinanceWidgetFiles.read(), kind: .source,
            source: WidgetSource(rawValue: configuration.source.rawValue), showValues: configuration.showValues)
    }
    func timeline(for configuration: RemainingSourceIntent, in context: Context) async -> Timeline<FinanceEntry> {
        Timeline(entries: entries(snapshot: FinanceWidgetFiles.read(), kind: .source,
            source: WidgetSource(rawValue: configuration.source.rawValue), showValues: configuration.showValues),
            policy: .after(Date().addingTimeInterval(1800)))
    }
}

@available(iOS 17.0, *)
private struct VisibilityProvider: AppIntentTimelineProvider {
    let kind: FinanceWidgetKind
    func placeholder(in context: Context) -> FinanceEntry {
        FinanceEntry(date: Date(), snapshot: .empty, kind: kind, source: nil, showValues: false)
    }
    func snapshot(for configuration: FinancialSummaryIntent, in context: Context) async -> FinanceEntry {
        FinanceEntry(date: Date(), snapshot: context.isPreview ? .empty : FinanceWidgetFiles.read(),
            kind: kind, source: nil, showValues: configuration.showValues)
    }
    func timeline(for configuration: FinancialSummaryIntent, in context: Context) async -> Timeline<FinanceEntry> {
        Timeline(entries: entries(snapshot: FinanceWidgetFiles.read(), kind: kind, showValues: configuration.showValues),
            policy: .after(Date().addingTimeInterval(1800)))
    }
}

private struct LegacyProvider: TimelineProvider {
    let kind: FinanceWidgetKind
    let source: WidgetSource?
    func placeholder(in context: Context) -> FinanceEntry {
        FinanceEntry(date: Date(), snapshot: .empty, kind: kind, source: source, showValues: false)
    }
    func getSnapshot(in context: Context, completion: @escaping (FinanceEntry) -> Void) {
        completion(FinanceEntry(date: Date(), snapshot: context.isPreview ? .empty : FinanceWidgetFiles.read(),
            kind: kind, source: source, showValues: true))
    }
    func getTimeline(in context: Context, completion: @escaping (Timeline<FinanceEntry>) -> Void) {
        completion(Timeline(entries: entries(snapshot: FinanceWidgetFiles.read(), kind: kind, source: source, showValues: true),
            policy: .after(Date().addingTimeInterval(1800))))
    }
}

private struct WidgetMoney: View {
    let text: String
    let size: CGFloat
    var negative = false
    var onAccent = false
    @ScaledMetric(relativeTo: .body) private var scale: CGFloat = 1

    private var content: Text {
        if let prefix = text.range(of: "R$") {
            return Text(String(text[..<prefix.lowerBound])).font(.system(size: size * scale, weight: .semibold))
                + Text("R$").font(.system(size: size * scale * 0.72, weight: .medium))
                + Text(String(text[prefix.upperBound...])).font(.system(size: size * scale, weight: .semibold))
        }
        return Text(text).font(.system(size: size * scale, weight: .semibold))
    }
    var body: some View {
        content.monospacedDigit().lineLimit(1).minimumScaleFactor(0.5)
            .foregroundColor(negative ? (onAccent ? Color(red: 1, green: 0.83, blue: 0.88) : .red) : (onAccent ? .white : .primary))
            .privacySensitive()
    }
}

private struct FinanceWidgetView: View {
    let entry: FinanceEntry
    @Environment(\.widgetFamily) private var family
    @Environment(\.colorScheme) private var colorScheme
    private var dark: Bool { colorScheme == .dark }
    private var visible: Bool { entry.showValues && entry.snapshot.hasValues(at: entry.date) }
    private var categoryVisible: Bool {
        entry.showValues && entry.snapshot.isCurrent(at: entry.date) &&
        !["hidden", "signed_out"].contains(entry.snapshot.status) &&
        ["ready", "stale"].contains(entry.snapshot.categoryData?.status ?? "")
    }
    private var month: String {
        let formatter = DateFormatter()
        formatter.locale = Locale(identifier: "pt_BR")
        formatter.dateFormat = "MMMM"
        return formatter.string(from: entry.date).capitalized
    }
    private func amount(_ value: String) -> String {
        if visible { return value.isEmpty ? "—" : value }
        return entry.snapshot.hasValues(at: entry.date) || entry.snapshot.status == "hidden" ? "••••" : "—"
    }
    private func source(_ source: WidgetSource) -> FinanceSourceValue? { entry.snapshot.sources.first { $0.id == source.rawValue } }

    private func sourceColumn(_ item: WidgetSource, size: CGFloat) -> some View {
        VStack(alignment: .leading, spacing: 5) {
            Text(item.label).font(.caption).foregroundColor(.secondary).lineLimit(1).minimumScaleFactor(0.8)
            WidgetMoney(text: amount(source(item)?.remaining ?? ""), size: size, negative: visible && source(item)?.negative == true)
        }.frame(maxWidth: .infinity, alignment: .leading)
    }

    private var balances: some View {
        VStack(alignment: .leading, spacing: family == .systemLarge ? 22 : 10) {
            HStack {
                Text("Restante do mês").font(.headline).lineLimit(1).minimumScaleFactor(0.8)
                Spacer(minLength: 8)
                Text(month).font(.caption).foregroundColor(.secondary)
            }
            Spacer(minLength: 0)
            HStack(alignment: .firstTextBaseline, spacing: 14) {
                sourceColumn(.salary, size: family == .systemLarge ? 30 : 24)
                sourceColumn(.advance, size: family == .systemLarge ? 30 : 24)
            }
            Spacer(minLength: 0)
            HStack(alignment: .firstTextBaseline, spacing: 8) {
                sourceColumn(.extra, size: family == .systemLarge ? 20 : 16)
                sourceColumn(.va, size: family == .systemLarge ? 20 : 16)
                sourceColumn(.vr, size: family == .systemLarge ? 20 : 16)
            }.padding(family == .systemLarge ? 14 : 10)
                .background(dark ? Color(red: 0.16, green: 0.20, blue: 0.30) : Color(red: 0.94, green: 0.93, blue: 1), in: RoundedRectangle(cornerRadius: 17))
        }
    }

    private var summary: some View {
        VStack(alignment: .leading, spacing: 5) {
            Text("Resumo").font(.headline).foregroundColor(.white)
            Spacer(minLength: 0)
            Text("Disponível").font(.caption).foregroundColor(.white.opacity(0.8))
            WidgetMoney(text: amount(entry.snapshot.available), size: family == .systemSmall ? 25 : 32,
                negative: visible && entry.snapshot.availableNegative, onAccent: true)
            Spacer(minLength: 0)
            summaryRow("Recebido", value: entry.snapshot.income)
            summaryRow("Gasto", value: entry.snapshot.expense)
            if visible && !entry.snapshot.excludedBenefits.isEmpty {
                Text(entry.snapshot.excludedBenefits).font(.system(size: 9)).foregroundColor(.white.opacity(0.8))
            }
        }
    }

    private func summaryRow(_ title: String, value: String) -> some View {
        HStack(spacing: 4) {
            Text(title).font(.caption2).foregroundColor(.white.opacity(0.8))
            Spacer(minLength: 0)
            WidgetMoney(text: amount(value), size: family == .systemSmall ? 12 : 15, onAccent: true)
        }
    }

    private var categories: some View {
        let items = categoryVisible ? entry.snapshot.categoryData?.items ?? [] : []
        let masked = !entry.showValues || entry.snapshot.status == "hidden"
        return VStack(alignment: .leading, spacing: 8) {
            Text("Categorias").font(.headline)
            Spacer(minLength: 0)
            ForEach(0..<3, id: \.self) { index in
                if masked || index < items.count {
                    HStack(spacing: 5) {
                        RoundedRectangle(cornerRadius: 2).fill([Color.purple, Color.teal, Color.blue][index]).frame(width: 3, height: 12)
                        Text(masked ? "••••" : items[index].name).font(.caption2).lineLimit(1)
                            .privacySensitive().accessibilityLabel(masked ? "Categoria oculta" : items[index].name)
                        Spacer(minLength: 2)
                        WidgetMoney(text: masked ? "••••" : items[index].amount, size: family == .systemSmall ? 11 : 14,
                            negative: !masked && items[index].negative)
                    }
                }
            }
            Spacer(minLength: 0)
            if !items.isEmpty {
                Text(items.count == 1 ? "Maior gasto" : "\(items.count) maiores gastos").font(.system(size: 10)).foregroundColor(.secondary)
            }
        }
    }

    private var singleSource: some View {
        let selected = entry.source ?? .salary
        return VStack(alignment: .leading, spacing: 6) {
            Text(selected.label).font(.headline)
            Text(month).font(.caption).foregroundColor(.secondary)
            Spacer(minLength: 0)
            WidgetMoney(text: amount(source(selected)?.remaining ?? ""), size: 28, negative: visible && source(selected)?.negative == true)
            Spacer(minLength: 0)
            Text("Restante do mês").font(.caption).foregroundColor(.secondary)
        }
    }

    @ViewBuilder private var surface: some View {
        if entry.kind == .summary {
            LinearGradient(colors: [Color(red: 0.16, green: 0.46, blue: 0.94), Color(red: 0.25, green: 0.20, blue: 0.65)], startPoint: .topLeading, endPoint: .bottomTrailing)
        } else {
            dark ? Color(red: 0.082, green: 0.118, blue: 0.208) : Color.white
        }
    }

    private var content: some View {
        VStack(alignment: .leading, spacing: 5) {
            Group {
                switch entry.kind {
                case .balances: balances
                case .categories: categories
                case .summary: summary
                case .source: singleSource
                }
            }.frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
            let notice = entry.snapshot.statusText(at: entry.date, showValues: entry.showValues, categories: entry.kind == .categories)
            if !notice.isEmpty {
                Text(notice).font(.system(size: 10)).foregroundColor(entry.kind == .summary ? .white.opacity(0.8) : .secondary).lineLimit(2)
            }
        }.widgetURL(URL(string: "sobraai://home"))
    }

    var body: some View {
        if #available(iOS 17.0, *) { content.containerBackground(for: .widget) { surface } }
        else { content.padding(16).background(surface) }
    }
}

@available(iOS 17.0, *)
private struct RemainingSourceWidget: Widget {
    var body: some WidgetConfiguration {
        AppIntentConfiguration(kind: "sobraai.remaining", intent: RemainingSourceIntent.self, provider: SourceProvider()) { FinanceWidgetView(entry: $0) }
            .configurationDisplayName("Restante por fonte").description("Uma fonte de renda no mês atual.")
            .supportedFamilies([.systemSmall, .systemMedium])
    }
}

@available(iOS 17.0, *)
private struct MonthlyBalancesWidget: Widget {
    var body: some WidgetConfiguration {
        AppIntentConfiguration(kind: "sobraai.monthly", intent: FinancialSummaryIntent.self, provider: VisibilityProvider(kind: .balances)) { FinanceWidgetView(entry: $0) }
            .configurationDisplayName("Restante do mês").description("Salário, adiantamento, renda extra, VA e VR de uma vez.")
            .supportedFamilies([.systemMedium, .systemLarge])
    }
}

@available(iOS 17.0, *)
private struct CategoryExpensesWidget: Widget {
    var body: some WidgetConfiguration {
        AppIntentConfiguration(kind: "sobraai.categories", intent: FinancialSummaryIntent.self, provider: VisibilityProvider(kind: .categories)) { FinanceWidgetView(entry: $0) }
            .configurationDisplayName("Categorias").description("Os três maiores gastos por categoria. Recurso Premium.")
            .supportedFamilies([.systemSmall, .systemMedium, .systemLarge])
    }
}

@available(iOS 17.0, *)
private struct FinancialSummaryWidget: Widget {
    var body: some WidgetConfiguration {
        AppIntentConfiguration(kind: "sobraai.summary", intent: FinancialSummaryIntent.self, provider: VisibilityProvider(kind: .summary)) { FinanceWidgetView(entry: $0) }
            .configurationDisplayName("Resumo financeiro").description("Disponível, recebido e gasto no mês atual.")
            .supportedFamilies([.systemSmall, .systemMedium, .systemLarge])
    }
}

private struct LegacyFinanceWidget: Widget {
    let kind: FinanceWidgetKind
    var source: WidgetSource? = nil
    private var identifier: String {
        switch kind {
        case .balances: return "sobraai.monthly"
        case .categories: return "sobraai.categories"
        case .summary: return "sobraai.summary"
        case .source: return "sobraai.remaining.\((source ?? .salary).rawValue)"
        }
    }
    private var title: String {
        switch kind {
        case .balances: return "Restante do mês"
        case .categories: return "Categorias"
        case .summary: return "Resumo financeiro"
        case .source: return "Restante · \((source ?? .salary).label)"
        }
    }
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: identifier, provider: LegacyProvider(kind: kind, source: source)) { FinanceWidgetView(entry: $0) }
            .configurationDisplayName(title).description("Dados do mês atual na sua tela inicial.")
            .supportedFamilies(kind == .balances ? [.systemMedium, .systemLarge] : kind == .source ? [.systemSmall, .systemMedium] : [.systemSmall, .systemMedium, .systemLarge])
    }
}

private struct LegacySourceWidgets: WidgetBundle {
    var body: some Widget {
        LegacyFinanceWidget(kind: .source, source: .salary)
        LegacyFinanceWidget(kind: .source, source: .advance)
        LegacyFinanceWidget(kind: .source, source: .extra)
        LegacyFinanceWidget(kind: .source, source: .va)
        LegacyFinanceWidget(kind: .source, source: .vr)
    }
}

@main
struct SobraAiWidgets: WidgetBundle {
    var body: some Widget {
        if #available(iOS 17.0, *) {
            return WidgetBundleBuilder.buildBlock(MonthlyBalancesWidget(), CategoryExpensesWidget(), FinancialSummaryWidget(), RemainingSourceWidget())
        } else {
            return WidgetBundleBuilder.buildBlock(LegacySourceWidgets().body, LegacyFinanceWidget(kind: .balances),
                LegacyFinanceWidget(kind: .categories), LegacyFinanceWidget(kind: .summary))
        }
    }
}
