import BackgroundTasks
import WidgetKit
import Combine
import SwiftUI
import UIKit
import SobraAiUI

private let startupBackground = UIColor(named: "StartupBackground") ?? .systemBackground

@MainActor
final class AppRuntime: ObservableObject {
    private let widgetBridge = FinanceWidgetBridge()
    let app: IosApp?

    init() {
        let raw = Bundle.main.object(forInfoDictionaryKey: "ApiBaseURL") as? String ?? ""
        let parts = URLComponents(string: raw)
        if let parts, parts.scheme == "https", let host = parts.host, !host.isEmpty,
           parts.user == nil, parts.password == nil, parts.query == nil, parts.fragment == nil {
            app = IosApp(apiBaseUrl: raw, sessionService: Bundle.main.bundleIdentifier! + ".session")
        } else {
            app = nil
        }
    }
}

private struct ComposeView: UIViewControllerRepresentable {
    let runtime: IosApp
    func makeUIViewController(context: Context) -> UIViewController { runtime.viewController() }
    func updateUIViewController(_ uiViewController: UIViewController, context: Context) {}
}

final class WidgetBackgroundDelegate: NSObject, UIApplicationDelegate {
    static var identifier: String { Bundle.main.bundleIdentifier! + ".widget-refresh" }
    func application(_ application: UIApplication, didFinishLaunchingWithOptions launchOptions: [UIApplication.LaunchOptionsKey: Any]? = nil) -> Bool {
        BGTaskScheduler.shared.register(forTaskWithIdentifier: Self.identifier, using: nil) { task in
            guard let refreshTask = task as? BGAppRefreshTask else { task.setTaskCompleted(success: false); return }
            Self.schedule()
            let operation = Task {
                let refreshed = await FinanceWidgetSync.shared.refresh()
                if refreshed { WidgetCenter.shared.reloadAllTimelines() }
                refreshTask.setTaskCompleted(success: refreshed)
            }
            refreshTask.expirationHandler = { operation.cancel() }
        }
        if FinanceWidgetSync.remotePushEnabled {
            if #available(iOS 26.0, *) { } else { application.registerForRemoteNotifications() }
        }
        Self.schedule()
        return true
    }
    static func schedule() {
        let request = BGAppRefreshTaskRequest(identifier: identifier)
        request.earliestBeginDate = Date().addingTimeInterval(1800)
        try? BGTaskScheduler.shared.submit(request)
    }
    func application(_ application: UIApplication, didRegisterForRemoteNotificationsWithDeviceToken deviceToken: Data) {
        let token = deviceToken.map { String(format: "%02x", $0) }.joined()
        Task { await FinanceWidgetSync.shared.updatePush(token) }
    }
    func application(_ application: UIApplication, didReceiveRemoteNotification userInfo: [AnyHashable: Any],
        fetchCompletionHandler completionHandler: @escaping (UIBackgroundFetchResult) -> Void) {
        Task {
            let refreshed = await FinanceWidgetSync.shared.refresh()
            if refreshed { WidgetCenter.shared.reloadAllTimelines() }
            completionHandler(refreshed ? .newData : .failed)
        }
    }
}

@main
struct SobraAiApplication: App {
    @UIApplicationDelegateAdaptor(WidgetBackgroundDelegate.self) private var widgetBackgroundDelegate
    @StateObject private var runtime = AppRuntime()
    @Environment(\.scenePhase) private var phase

    var body: some Scene {
        WindowGroup {
            ZStack {
                if let app = runtime.app {
                    ComposeView(runtime: app).ignoresSafeArea(.all)
                } else {
                    VStack(spacing: 16) {
                        Text("Configuração necessária").font(.title2)
                        Text("Configure o endereço HTTPS da API no projeto iOS para entrar no SobraAi.")
                    }.padding()
                }
                if phase != .active && (phase != .inactive || runtime.app?.canKeepStartupLoginVisible() != true) {
                    Color(uiColor: startupBackground).ignoresSafeArea()
                    Image("StartupIcon")
                        .accessibilityLabel("Aplicativo protegido")
                }
            }
            .background(Color(uiColor: startupBackground).ignoresSafeArea())
            .onAppear {
                if phase == .active { runtime.app?.enterForeground() }
            }
            .onReceive(NotificationCenter.default.publisher(for: UIApplication.willResignActiveNotification)) { _ in
                runtime.app?.enterInactive()
            }
            .onReceive(NotificationCenter.default.publisher(for: UIApplication.didBecomeActiveNotification)) { _ in
                if phase == .active { runtime.app?.enterForeground() }
            }
            .onChange(of: phase) { next in
                if next == .inactive { runtime.app?.enterInactive() }
                if next == .background { runtime.app?.enterBackground(); WidgetBackgroundDelegate.schedule() }
                if next == .active { runtime.app?.enterForeground() }
            }
            .onOpenURL { url in
                if url.scheme == "sobraai", url.host == "home", phase == .active {
                    runtime.app?.enterForeground()
                }
            }
        }
    }
}
