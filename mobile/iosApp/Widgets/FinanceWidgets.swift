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
}

@available(iOS 17.0, *)
struct FinancialSummaryIntent: WidgetConfigurationIntent {
    static var title: LocalizedStringResource = "SobraAí"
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
        FinanceEntry(date: Date(), snapshot: .preview, kind: .source, source: .salary, showValues: true)
    }
    func snapshot(for configuration: RemainingSourceIntent, in context: Context) async -> FinanceEntry {
        FinanceEntry(date: Date(), snapshot: context.isPreview ? .preview : FinanceWidgetFiles.read(), kind: .source,
            source: WidgetSource(rawValue: configuration.source.rawValue), showValues: true)
    }
    func timeline(for configuration: RemainingSourceIntent, in context: Context) async -> Timeline<FinanceEntry> {
        _ = await FinanceWidgetSync.shared.refresh()
        return Timeline(entries: entries(snapshot: FinanceWidgetFiles.read(), kind: .source,
            source: WidgetSource(rawValue: configuration.source.rawValue), showValues: true),
            policy: .after(Date().addingTimeInterval(1800)))
    }
}

@available(iOS 17.0, *)
private struct VisibilityProvider: AppIntentTimelineProvider {
    let kind: FinanceWidgetKind
    func placeholder(in context: Context) -> FinanceEntry {
        FinanceEntry(date: Date(), snapshot: .preview, kind: kind, source: nil, showValues: true)
    }
    func snapshot(for configuration: FinancialSummaryIntent, in context: Context) async -> FinanceEntry {
        FinanceEntry(date: Date(), snapshot: context.isPreview ? .preview : FinanceWidgetFiles.read(),
            kind: kind, source: nil, showValues: true)
    }
    func timeline(for configuration: FinancialSummaryIntent, in context: Context) async -> Timeline<FinanceEntry> {
        _ = await FinanceWidgetSync.shared.refresh()
        return Timeline(entries: entries(snapshot: FinanceWidgetFiles.read(), kind: kind, showValues: true),
            policy: .after(Date().addingTimeInterval(1800)))
    }
}

private struct LegacyProvider: TimelineProvider {
    let kind: FinanceWidgetKind
    let source: WidgetSource?
    func placeholder(in context: Context) -> FinanceEntry {
        FinanceEntry(date: Date(), snapshot: .preview, kind: kind, source: source, showValues: true)
    }
    func getSnapshot(in context: Context, completion: @escaping (FinanceEntry) -> Void) {
        completion(FinanceEntry(date: Date(), snapshot: context.isPreview ? .preview : FinanceWidgetFiles.read(),
            kind: kind, source: source, showValues: true))
    }
    func getTimeline(in context: Context, completion: @escaping (Timeline<FinanceEntry>) -> Void) {
        Task {
            _ = await FinanceWidgetSync.shared.refresh()
            completion(Timeline(entries: entries(snapshot: FinanceWidgetFiles.read(), kind: kind, source: source, showValues: true),
                policy: .after(Date().addingTimeInterval(1800))))
        }
    }
}

private struct WidgetMoney: View {
    let text: String
    let size: CGFloat
    var negative = false
    var onAccent = false
    var maximumHeight: CGFloat = .infinity
    @ScaledMetric(relativeTo: .body) private var scale: CGFloat = 1

    private var content: Text {
        let fontSize = min(size * scale, maximumHeight / 1.2)
        var value = AttributedString(text)
        value.font = .system(size: fontSize, weight: .bold)
        if let prefix = value.range(of: "R$") {
            value[prefix].font = .system(size: fontSize * 0.82, weight: .bold)
        }
        return Text(value)
    }
    var body: some View {
        content.monospacedDigit().lineLimit(1).minimumScaleFactor(0.5)
            .fixedSize(horizontal: false, vertical: true)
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

    private var dividerColor: Color {
        dark ? Color(red: 0.286, green: 0.38, blue: 0.463) : Color(red: 0.8, green: 0.835, blue: 0.882)
    }
    private func sourceColumn(_ item: WidgetSource, size: CGFloat, height: CGFloat) -> some View {
        VStack(spacing: min(3, height * 0.05)) {
            Text(item.label).font(.system(size: min(16, height * 0.3))).lineLimit(1).minimumScaleFactor(0.75)
                .fixedSize(horizontal: false, vertical: true)
            WidgetMoney(text: amount(source(item)?.remaining ?? ""), size: min(size, height * 0.45),
                negative: visible && source(item)?.negative == true, maximumHeight: height * 0.55)
        }.frame(maxWidth: .infinity)
    }
    private func sourceDivider(height: CGFloat) -> some View {
        Rectangle().fill(dividerColor).frame(width: 1, height: min(48, height))
    }
    private var balances: some View {
        GeometryReader { geometry in
            let rowHeight = max(0, (geometry.size.height - 34) / 2)
            let bandPadding: CGFloat = family == .systemLarge ? 9 : 4
            let bandHeight = max(0, rowHeight - bandPadding * 2)
            VStack(alignment: .leading, spacing: 5) {
                HStack {
                    Text("Restante do mês").font(.system(size: family == .systemLarge ? 22 : 20, weight: .bold))
                        .lineLimit(1).minimumScaleFactor(0.75)
                    Spacer(minLength: 8)
                    Text(month).font(.system(size: 12)).foregroundColor(.secondary).lineLimit(1)
                }.frame(height: 24)
                HStack(spacing: 4) {
                    sourceColumn(.salary, size: family == .systemLarge ? 30 : 25, height: rowHeight)
                    sourceDivider(height: rowHeight)
                    sourceColumn(.advance, size: family == .systemLarge ? 30 : 25, height: rowHeight)
                }.frame(height: rowHeight)
                HStack(spacing: 4) {
                    sourceColumn(.extra, size: 18, height: bandHeight)
                    sourceDivider(height: bandHeight)
                    sourceColumn(.va, size: 18, height: bandHeight)
                    sourceDivider(height: bandHeight)
                    sourceColumn(.vr, size: 18, height: bandHeight)
                }.padding(.vertical, bandPadding).padding(.horizontal, 5)
                    .frame(height: rowHeight)
                    .background(dark ? Color(red: 0.125, green: 0.224, blue: 0.325) : Color(red: 0.929, green: 0.957, blue: 1), in: RoundedRectangle(cornerRadius: 17))
            }
        }
    }
    private var summary: some View {
        GeometryReader { geometry in
            let benefits = visible ? entry.snapshot.excludedBenefits : ""
            let height = max(0, geometry.size.height - (benefits.isEmpty ? 0 : 14))
            let labelSize = min(family == .systemSmall ? 13 : 16, height * 0.1)
            let valueSize = min(family == .systemSmall ? 28 : 42, height * 0.23)
            let rowSize = min(family == .systemSmall ? 12 : 20, height * 0.13)
            VStack(alignment: .leading, spacing: 2) {
                Text("Resumo").font(.system(size: min(family == .systemSmall ? 18 : 22, height * 0.15), weight: .bold))
                    .foregroundColor(.white).lineLimit(1).fixedSize(horizontal: false, vertical: true)
                Spacer(minLength: 0)
                VStack(spacing: 2) {
                    Text("Disponível").font(.system(size: labelSize)).foregroundColor(.white).lineLimit(1)
                    WidgetMoney(text: amount(entry.snapshot.available), size: valueSize,
                        negative: visible && entry.snapshot.availableNegative, onAccent: true, maximumHeight: height * 0.28)
                }.frame(maxWidth: .infinity)
                Spacer(minLength: 0)
                summaryRow("Recebido", value: entry.snapshot.income, size: rowSize)
                Rectangle().fill(Color.white.opacity(0.4)).frame(height: 1)
                summaryRow("Gasto", value: entry.snapshot.expense, size: rowSize)
                if !benefits.isEmpty {
                    Text(benefits).font(.system(size: 10)).foregroundColor(.white.opacity(0.9))
                        .lineLimit(1).minimumScaleFactor(0.8).frame(height: 12)
                }
            }.frame(height: geometry.size.height)
        }
    }
    private func summaryRow(_ title: String, value: String, size: CGFloat) -> some View {
        HStack(spacing: 4) {
            Text(title).font(.system(size: size)).foregroundColor(.white).lineLimit(1)
                .minimumScaleFactor(0.8).fixedSize(horizontal: false, vertical: true).layoutPriority(1)
            Spacer(minLength: 0)
            WidgetMoney(text: amount(value), size: size, onAccent: true, maximumHeight: size * 1.2)
        }
    }
    private var categories: some View {
        let items = categoryVisible ? entry.snapshot.categoryData?.items ?? [] : []
        let masked = !entry.showValues || entry.snapshot.status == "hidden"
        return GeometryReader { geometry in
            let titleSize: CGFloat = family == .systemSmall ? 18 : 22
            let captionHeight: CGFloat = items.isEmpty ? 0 : 16
            let rowHeight = max(0, (geometry.size.height - titleSize * 1.3 - captionHeight - 8) / 3)
            VStack(alignment: .leading, spacing: 4) {
                Text("Categorias").font(.system(size: titleSize, weight: .bold)).lineLimit(1)
                    .fixedSize(horizontal: false, vertical: true)
                Spacer(minLength: 0)
                ForEach(0..<3, id: \.self) { index in
                    if masked || index < items.count {
                        VStack(spacing: min(4, rowHeight * 0.1)) {
                            HStack(spacing: family == .systemSmall ? 4 : 8) {
                                RoundedRectangle(cornerRadius: 3)
                                    .fill([Color(red: 0.5, green: 0.39, blue: 0.95), Color(red: 0.1, green: 0.71, blue: 0.65), Color(red: 0.25, green: 0.55, blue: 0.9)][index])
                                    .frame(width: 7, height: min(22, rowHeight * 0.6))
                                Text(masked ? "••••" : items[index].name)
                                    .font(.system(size: min(family == .systemSmall ? 13 : 17, rowHeight * 0.5))).lineLimit(1)
                                    .frame(maxWidth: .infinity, alignment: .leading)
                                    .privacySensitive().accessibilityLabel(masked ? "Categoria oculta" : items[index].name)
                                WidgetMoney(text: masked ? "••••" : items[index].amount,
                                    size: min(family == .systemSmall ? 14 : 19, rowHeight * 0.6),
                                    negative: !masked && items[index].negative, maximumHeight: rowHeight * 0.75)
                            }
                            Rectangle().fill(dividerColor).frame(height: 1)
                        }.frame(height: rowHeight)
                    }
                }
                Spacer(minLength: 0)
                if !items.isEmpty {
                    Text(items.count == 1 ? "Maior gasto" : "\(items.count) maiores gastos")
                        .font(.system(size: family == .systemSmall ? 11 : 14)).foregroundColor(.secondary)
                        .lineLimit(1).minimumScaleFactor(0.8).frame(height: captionHeight)
                }
            }.frame(height: geometry.size.height)
        }
    }
    private var singleSource: some View {
        let selected = entry.source ?? .salary
        return GeometryReader { geometry in
            let scale = min(1, max(0, geometry.size.height / 125))
            VStack(alignment: .leading, spacing: 3) {
                Text(selected.label).font(.system(size: 22 * scale, weight: .bold)).lineLimit(1).minimumScaleFactor(0.75)
                    .fixedSize(horizontal: false, vertical: true)
                Text(month).font(.system(size: 15 * scale)).foregroundColor(.secondary).lineLimit(1)
                Spacer(minLength: 0)
                WidgetMoney(text: amount(source(selected)?.remaining ?? ""), size: 32 * scale,
                    negative: visible && source(selected)?.negative == true, maximumHeight: geometry.size.height * 0.34)
                Spacer(minLength: 0)
                Text("Restante do mês").font(.system(size: 14 * scale)).foregroundColor(.secondary).lineLimit(1)
            }.frame(height: geometry.size.height)
        }
    }

    @ViewBuilder private var surface: some View {
        if entry.kind == .summary {
            LinearGradient(colors: [Color(red: 0.035, green: 0.392, blue: 0.855), Color(red: 0.082, green: 0.247, blue: 0.533)], startPoint: .topLeading, endPoint: .bottomTrailing)
        } else {
            dark ? Color(red: 0.051, green: 0.106, blue: 0.153) : Color.white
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
            Text(notice.isEmpty ? " " : notice).font(.system(size: 10))
                .foregroundColor(entry.kind == .summary ? .white.opacity(0.8) : .secondary)
                .lineLimit(1).minimumScaleFactor(0.8).fixedSize(horizontal: false, vertical: true)
                .frame(height: 14, alignment: .leading).layoutPriority(1).accessibilityHidden(notice.isEmpty)
        }.widgetURL(URL(string: "sobraai://home"))
            .transaction { transaction in
                transaction.animation = nil
                transaction.disablesAnimations = true
            }
    }

    var body: some View {
        if #available(iOS 17.0, *) { content.contentTransition(.identity).containerBackground(for: .widget) { surface } }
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

    init() {
        kind = .balances
    }

    init(kind: FinanceWidgetKind, source: WidgetSource? = nil) {
        self.kind = kind
        self.source = source
    }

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

@available(iOS 26.0, *)
private struct FinanceWidgetPushHandler: WidgetPushHandler {
    func pushTokenDidChange(_ pushInfo: WidgetPushInfo, widgets: [WidgetInfo]) {
        let token = widgets.isEmpty ? "" : pushInfo.token.map { String(format: "%02x", $0) }.joined()
        Task { await FinanceWidgetSync.shared.updatePush(token) }
    }
}

@available(iOS 26.0, *)
private struct PushEnabledWidget<Base: Widget>: Widget {
    init() { }
    var body: some WidgetConfiguration { Base().body.pushHandler(FinanceWidgetPushHandler.self) }
}

private struct CompatibilityWidgets: WidgetBundle {
    var body: some Widget {
        if #available(iOS 17.0, *) {
            return WidgetBundleBuilder.buildBlock(MonthlyBalancesWidget(), CategoryExpensesWidget(), FinancialSummaryWidget(), RemainingSourceWidget())
        } else {
            return WidgetBundleBuilder.buildBlock(LegacySourceWidgets().body, LegacyFinanceWidget(kind: .balances),
                LegacyFinanceWidget(kind: .categories), LegacyFinanceWidget(kind: .summary))
        }
    }
}

@main
struct SobraAiWidgets: WidgetBundle {
    var body: some Widget {
        #if WIDGET_REMOTE_PUSH
        if #available(iOS 26.0, *) {
            return WidgetBundleBuilder.buildBlock(PushEnabledWidget<MonthlyBalancesWidget>(), PushEnabledWidget<CategoryExpensesWidget>(),
                PushEnabledWidget<FinancialSummaryWidget>(), PushEnabledWidget<RemainingSourceWidget>())
        } else {
            return WidgetBundleBuilder.buildBlock(CompatibilityWidgets().body)
        }
        #else
        CompatibilityWidgets().body
        #endif
    }
}
