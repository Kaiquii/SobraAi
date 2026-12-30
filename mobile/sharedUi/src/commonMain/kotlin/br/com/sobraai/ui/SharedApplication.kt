package br.com.sobraai.ui

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.AccountBalanceWallet
import androidx.compose.material.icons.filled.Fingerprint
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.saveable.rememberSaveableStateHolder
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import br.com.sobraai.ui.runtime.*
import com.example.appfinanceiro.core.designsystem.theme.AppFinanceiroTheme
import com.example.appfinanceiro.core.update.AppUpdateGate
import com.example.appfinanceiro.core.designsystem.components.FinancialPrivacyProvider
import com.example.appfinanceiro.core.designsystem.components.AppNotification
import com.example.appfinanceiro.core.designsystem.components.LocalBottomBarHeightReporter
import com.example.appfinanceiro.feature.login.*
import com.example.appfinanceiro.feature.login.components.*
import com.example.appfinanceiro.feature.patrimonio.PatrimonyScreen
import com.example.appfinanceiro.feature.home.HomeScreen
import com.example.appfinanceiro.feature.despesas.DespesasScreen
import com.example.appfinanceiro.feature.despesas.components.*
import com.example.appfinanceiro.feature.perfil.PerfilScreen
import com.example.appfinanceiro.feature.perfil.components.*
import com.example.appfinanceiro.feature.relatorios.*
import com.example.appfinanceiro.feature.assistant.AssistantScreen

@Composable
fun SobraAiApp(services: UiServices) {
    val controller = services.controller
    val state by controller.state.collectAsState()
    val widgets = rememberFinanceWidgets(services)
    LaunchedEffect(state.route) {
        if (state.route != AppRoute.Home) { services.widgets.authorize(null); widgets.clear() }
    }
    val snackbars = remember { SnackbarHostState() }
    var bottomBarHeightPx by remember { mutableIntStateOf(0) }
    val reportBottomBarHeight = remember { { height: Int -> bottomBarHeightPx = height } }
    LaunchedEffect(controller, state.route) {
        if (state.route == AppRoute.Locked) {
            withFrameNanos { }
            withFrameNanos { }
            controller.onLockedScreenReady()
        }
    }
    LaunchedEffect(services) { snackbars.collectAppNotifications(services.messages) }
    LaunchedEffect(services.session) {
        services.session.token.collect { token ->
            if (token.isNullOrBlank() && controller.state.value.route == AppRoute.Home) controller.logout()
        }
    }
    CompositionLocalProvider(LocalUiServices provides services, LocalBottomBarHeightReporter provides reportBottomBarHeight) {
        AppFinanceiroTheme {
            Surface(Modifier.fillMaxSize(), color = MaterialTheme.colorScheme.background) {
                Box(Modifier.fillMaxSize()) {
                    when (state.route) {
                        AppRoute.Loading -> Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) { AppLoadingIndicator() }
                        AppRoute.Login, AppRoute.Locked -> LoginScreen({ controller.accountRoute(AppRoute.Register) }, { controller.accountRoute(AppRoute.Recovery) })
                        AppRoute.Register -> RegisterScreen({ controller.accountRoute(AppRoute.Login) }, { controller.accountRoute(AppRoute.Login) })
                        AppRoute.Recovery -> EsqueciSenhaScreen(onNavigateBack = { controller.accountRoute(AppRoute.Login) })
                        AppRoute.Home -> FinancialPrivacyProvider {
                            FinanceWidgetEffects(services, widgets)
                            SignedInScreens(services)
                        }
                        AppRoute.BiometricOffer -> GateScreen("Ativar ${controller.biometricKind.label}?",
                            "Use ${controller.biometricKind.label} para proteger o acesso à sua conta no SobraAi.", state,
                            "Ativar ${controller.biometricKind.label}", { controller.finishLogin(true) }, "Agora não", { controller.finishLogin(false) }, biometricIcon(controller.biometricKind))
                        AppRoute.StorageError -> GateScreen("Sessão indisponível", "Seus dados ficam protegidos no aparelho.", state,
                            "Tentar novamente", controller::restore, "Encerrar sessão", { controller.logout() })
                    }
                    SnackbarHost(snackbars, Modifier.align(Alignment.BottomCenter)
                        .windowInsetsPadding(notificationInsets(WindowInsets.safeDrawing, bottomBarHeightPx))
                        .padding(bottom = 8.dp)) {
                        AppNotification(it)
                    }
                    AppUpdateGate()
                }
            }
        }
    }
}

internal enum class Screen { Home, Expenses, Reports, Profile, Assistant, NewExpense, EditExpense, Incomes, Categories, EditProfile, Commitments, Help, Patrimony, PremiumSubscription, PremiumPlans }

@Composable
private fun SignedInScreens(services: UiServices) {
    var screen by rememberSaveable { mutableStateOf(Screen.Home.name) }
    var parent by rememberSaveable { mutableStateOf(Screen.Home.name) }
    var expenseId by rememberSaveable { mutableIntStateOf(0) }
    var pendingPremium by rememberSaveable { mutableStateOf<String?>(null) }
    var premiumOrigin by rememberSaveable { mutableStateOf(Screen.Profile.name) }
    var premiumDestination by rememberSaveable { mutableStateOf<String?>(null) }
    val access by services.controller.premiumAccess.collectAsState()
    val selected = Screen.valueOf(screen)
    val billing = services.premiumBilling
    val visible = if (selected == Screen.PremiumPlans && billing == null) Screen.PremiumSubscription
        else visibleScreen(selected, Screen.valueOf(parent), access)
    val notice = if (access.isAllowed) null else {
        pendingPremium?.let { Screen.valueOf(it) }?.premiumArea ?: selected.premiumArea
    }

    fun show(destination: Screen, isTab: Boolean) {
        if (!isTab) parent = screen
        screen = destination.name
    }
    fun navigate(destination: Screen, isTab: Boolean) {
        premiumDestination = null
        if (destination.premiumArea != null && !access.isAllowed) {
            pendingPremium = destination.name
            services.controller.refreshPremiumAccess()
        } else {
            show(destination, isTab)
        }
    }
    fun tab(index: Int) = navigate(listOf(Screen.Home, Screen.Expenses, Screen.Reports, Screen.Profile)[index], isTab = true)
    fun open(destination: Screen) = navigate(destination, isTab = false)
    fun openPremiumDetails() {
        premiumOrigin = visible.name
        premiumDestination = pendingPremium ?: selected.takeIf { it.premiumArea != null }?.name
        pendingPremium = null
        screen = Screen.PremiumSubscription.name
        services.controller.refreshPremiumAccess()
    }
    fun back() {
        screen = when (Screen.valueOf(screen)) {
            Screen.PremiumPlans -> if (billing == null) premiumOrigin else Screen.PremiumSubscription.name
            Screen.PremiumSubscription -> premiumOrigin.also { premiumDestination = null }
            else -> parent
        }
    }
    fun add() = open(Screen.NewExpense)
    fun expired() = services.controller.logout("Sua sessão expirou. Entre novamente.")
    LaunchedEffect(access.isAllowed, pendingPremium) {
        if (!access.isAllowed) return@LaunchedEffect
        val destination = pendingPremium?.let { Screen.valueOf(it) } ?: return@LaunchedEffect
        pendingPremium = null
        show(destination, isTab = destination == Screen.Reports)
    }
    LaunchedEffect(access.isAllowed, selected, premiumDestination) {
        if (!access.isAllowed || selected !in setOf(Screen.PremiumPlans, Screen.PremiumSubscription)) return@LaunchedEffect
        val destination = premiumDestination?.let { Screen.valueOf(it) } ?: Screen.PremiumSubscription
        if (selected == Screen.PremiumPlans || premiumDestination != null) {
            parent = premiumOrigin
            screen = destination.name
        }
        premiumDestination = null
    }
    val models = remember(services) { PresentationStore() }
    DisposableEffect(models) { onDispose { models.close() } }
    PlatformBackHandler(screen != Screen.Home.name) {
        if (Screen.valueOf(screen) in listOf(Screen.Expenses, Screen.Reports, Screen.Profile)) tab(0) else back()
    }
    val savedScreens = rememberSaveableStateHolder()
    LaunchedEffect(access) {
        if (access is PremiumAccessState.Verified && !access.isAllowed) {
            Screen.entries.filter { it.premiumArea != null }.forEach { protected ->
                models.removeRoute(protected.name)
                savedScreens.removeState(protected.name)
            }
        }
    }
    savedScreens.SaveableStateProvider(visible.name) {
      CompositionLocalProvider(LocalPresentationStore provides models, LocalPresentationRoute provides visible.name) {
      key(visible, expenseId) {
        when (visible) {
            Screen.Home -> HomeScreen(::tab, ::add, { open(Screen.Assistant) }, ::expired,
                onPatrimonyClick = { open(Screen.Patrimony) })
            Screen.Expenses -> DespesasScreen(::tab, ::add, { id -> expenseId = id; open(Screen.EditExpense) }, ::expired)
            Screen.Reports -> RelatoriosScreen(::tab, ::add, { open(Screen.Commitments) }, ::expired)
            Screen.Profile -> PerfilScreen({ services.controller.logout() }, ::tab, ::add,
                { open(Screen.Incomes) }, { open(Screen.Categories) }, { open(Screen.EditProfile) }, { open(Screen.Help) },
                onPatrimonyClick = { open(Screen.Patrimony) }, onSubscriptionClick = ::openPremiumDetails)
            Screen.Assistant -> AssistantScreen(::back, ::expired)
            Screen.NewExpense -> NovaDespesaScreen(::back)
            Screen.EditExpense -> EditarDespesaScreen(expenseId, ::back)
            Screen.Incomes -> ConfiguracoesRendaScreen(::back)
            Screen.Categories -> CategoriasScreen(::back)
            Screen.EditProfile -> EditarPerfilScreen(::back)
            Screen.Commitments -> InstallmentCommitmentsScreen(::back, ::expired)
            Screen.Patrimony -> PatrimonyScreen(::back, ::expired)
            Screen.Help -> AjudaScreen(::back)
            Screen.PremiumSubscription -> PremiumSubscriptionScreen(
                access, ::back, services.controller::refreshPremiumAccess, ::tab, ::add,
                onSubscribe = if (billing == null) null else ({ screen = Screen.PremiumPlans.name }),
                onManageGooglePlay = { services.native.openLink("https://play.google.com/store/account/subscriptions?sku=premium&package=br.com.sobraai.app") }
            )
            Screen.PremiumPlans -> if (billing != null) PremiumPlansScreen(services, billing, access, ::back, ::tab, ::add)
        }
      }
      }
    }
    notice?.let { area ->
        PremiumAreaNotice(area, access, onDismiss = {
            pendingPremium = null
            if (visible != selected) screen = visible.name
        }, onRetry = services.controller::refreshPremiumAccess,
            onViewBenefits = if (visible == Screen.PremiumSubscription || visible == Screen.PremiumPlans) null else ::openPremiumDetails)
    }
}

@Composable
internal fun AppLoadingIndicator(modifier: Modifier = Modifier, color: Color = MaterialTheme.colorScheme.primary,
    size: Dp = 18.dp, strokeWidth: Dp = 2.dp) {
    com.example.appfinanceiro.core.designsystem.components.AppLoadingIndicator(modifier, size, strokeWidth, color)
}
@Composable
private fun GateScreen(title: String, subtitle: String, state: AppState, primary: String,
    onPrimary: () -> Unit, secondary: String, onSecondary: () -> Unit,
    icon: ImageVector = Icons.Default.AccountBalanceWallet) {
    Column(Modifier.fillMaxSize().safeDrawingPadding().verticalScroll(rememberScrollState()).padding(24.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp), horizontalAlignment = Alignment.CenterHorizontally) {
        Spacer(Modifier.height(48.dp))
        AuthHeader(icon, "SobraAi", title, subtitle)
        state.message?.let { AuthErrorMessage(it) }
        AuthPrimaryButton(primary, state.busy, true, onPrimary)
        TextButton(onClick = onSecondary, enabled = !state.busy) { Text(secondary) }
    }
}
internal fun biometricIcon(kind: BiometricKind): ImageVector = if (kind == BiometricKind.FaceId) FaceIdIcon else Icons.Default.Fingerprint
@Composable
internal expect fun PlatformBackHandler(enabled: Boolean, onBack: () -> Unit)
