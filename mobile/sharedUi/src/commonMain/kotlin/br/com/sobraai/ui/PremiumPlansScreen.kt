package br.com.sobraai.ui

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Lock
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import br.com.sobraai.ui.runtime.UiServices
import com.example.appfinanceiro.core.data.ApiResponseException
import com.example.appfinanceiro.core.data.SessionExpiredException
import com.example.appfinanceiro.core.designsystem.components.AppDataErrorBanner
import com.example.appfinanceiro.core.designsystem.components.StandardBottomBar
import com.example.appfinanceiro.core.network.PremiumBillingApi
import com.example.appfinanceiro.core.network.PremiumBillingOverview
import com.example.appfinanceiro.core.network.PremiumPlan
import com.example.appfinanceiro.core.network.PlayCheckoutResult
import com.example.appfinanceiro.feature.perfil.components.SettingsPrimaryButton
import com.example.appfinanceiro.feature.perfil.components.SettingsTopBar
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch

internal fun PremiumPlan.savingsAgainst(monthly: PremiumPlan?): Long {
    if (id != "yearly" || months != 12 || monthly?.id != "monthly" || monthly.months != 1 ||
        currency != monthly.currency
    ) return 0
    return (monthly.amountCents * months - amountCents).coerceAtLeast(0)
}

@Composable
internal fun PremiumPlansScreen(
    services: UiServices,
    billing: PremiumBillingApi,
    access: PremiumAccessState,
    onBack: () -> Unit,
    onNavigate: (Int) -> Unit,
    onAdd: () -> Unit,
) {
    val token by services.session.token.collectAsState(initial = null)
    val foregroundRevision by services.controller.foregroundRevision.collectAsState()
    val scope = rememberCoroutineScope()
    var revision by remember { mutableIntStateOf(0) }
    var loading by remember(token) { mutableStateOf(true) }
    var overview by remember(token) { mutableStateOf<PremiumBillingOverview?>(null) }
    var loadError by remember(token) { mutableStateOf<String?>(null) }
    var submitting by remember(token) { mutableStateOf<String?>(null) }
    var checkoutError by remember(token) { mutableStateOf<String?>(null) }
    var playProduct by remember(token) { mutableStateOf<String?>(null) }
    val play = services.playPremiumCheckout
    val paymentChannel = if (play == null) "Mercado Pago" else "Google Play"

    LaunchedEffect(token, revision, foregroundRevision, billing, play) {
        val account = token ?: return@LaunchedEffect
        loading = true
        loadError = null
        var loadingPlayCatalog = false
        try {
            val latest = if (play == null) billing.getOverview(account) else {
                val offer = billing.googlePlayOffer(account)
                playProduct = offer.productId
                val accountOverview = PremiumBillingOverview(offer.access, offer.available, emptyList())
                if (!offer.available || offer.access.hasAccess) {
                    accountOverview
                } else {
                    loadingPlayCatalog = true
                    accountOverview.copy(plans = play.plans(offer.productId))
                }
            }
            ensureActive()
            if (services.session.token.first() == account) overview = latest
        } catch (failure: CancellationException) {
            throw failure
        } catch (_: SessionExpiredException) {
            if (services.session.token.first() == account) services.controller.logout("Sua sessão expirou. Entre novamente.")
        } catch (_: Exception) {
            ensureActive()
            loadError = if (loadingPlayCatalog) "Não foi possível carregar os planos do Google Play."
            else "Não foi possível consultar sua assinatura no SobraAí."
        } finally {
            loading = false
        }
    }

    val latest = overview
    val hasAccess = access.isAllowed || latest?.access?.hasAccess == true
    val checkoutStatus = latest?.checkout?.status
    val playStatus = latest?.access?.subscription?.takeIf { it.provider == "google_play" }?.status
    val canPurchase = latest?.available == true && !hasAccess && !loading && loadError == null &&
        checkoutStatus !in setOf("creating", "active", "paused") && playStatus !in setOf("pending", "paused", "active", "grace_period")

    fun startCheckout(plan: PremiumPlan) {
        val account = token ?: return
        if (!canPurchase || submitting != null) return
        submitting = plan.id
        checkoutError = null
        scope.launch {
            try {
                if (play != null) {
                    val product = playProduct ?: return@launch
                    val result = play.purchase(account, product, plan.id)
                    if (services.session.token.first() != account) return@launch
                    when (result) {
                        PlayCheckoutResult.Confirmed -> {
                            services.controller.refreshPremiumAccess()
                        }
                        PlayCheckoutResult.Pending -> checkoutError = "Pagamento pendente. O Premium será liberado após a confirmação."
                        PlayCheckoutResult.Canceled -> checkoutError = "Compra cancelada. Você pode escolher um plano quando quiser."
                    }
                    revision++
                    return@launch
                }
                val checkout = billing.startCheckout(account, plan.id)
                ensureActive()
                if (services.session.token.first() != account) return@launch
                val url = checkout.hostedUrlFor(plan.id)
                if (url == null) {
                    checkoutError = "Não foi possível abrir o checkout. Confira a situação em Minha assinatura."
                    revision++
                } else {
                    services.native.openLink(url)
                }
            } catch (failure: CancellationException) {
                throw failure
            } catch (_: SessionExpiredException) {
                if (services.session.token.first() == account) services.controller.logout("Sua sessão expirou. Entre novamente.")
            } catch (failure: Exception) {
                if (services.session.token.first() != account) return@launch
                checkoutError = when {
                    failure is ApiResponseException && failure.errorCode == "checkout_creating" ->
                        "O Mercado Pago ainda está preparando o checkout. Tente novamente em instantes."
                    failure is ApiResponseException && failure.statusCode == 409 ->
                        "Confira Minha assinatura antes de escolher outro plano."
                    else -> "Não foi possível concluir a compra pelo $paymentChannel. Tente novamente."
                }
                revision++
                services.controller.refreshPremiumAccess()
            } finally {
                submitting = null
            }
        }
    }

    Scaffold(
        containerColor = MaterialTheme.colorScheme.background,
        topBar = { SettingsTopBar("Planos Premium", onBack, refreshing = loading && latest != null) },
        bottomBar = {
            StandardBottomBar(
                itemSelecionado = 3,
                onItemClick = onNavigate,
                onAddClick = onAdd,
                showPremiumIndicator = access.showPremiumIndicator
            )
        }
    ) { padding ->
        BoxWithConstraints(
            Modifier.fillMaxSize().padding(padding).consumeWindowInsets(padding),
            contentAlignment = Alignment.TopCenter
        ) {
            val twoColumns = maxWidth >= 640.dp
            Column(
                Modifier.widthIn(max = 768.dp).fillMaxWidth().verticalScroll(rememberScrollState()).padding(16.dp),
                verticalArrangement = Arrangement.spacedBy(16.dp)
            ) {
                when {
                    hasAccess -> Text("Sua conta já tem acesso Premium.")
                    loadError != null -> AppDataErrorBanner(loadError.orEmpty(), onRetry = { revision++ })
                    loading && latest == null -> Row(
                        horizontalArrangement = Arrangement.spacedBy(8.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        AppLoadingIndicator()
                        Text("Carregando planos…")
                    }
                }
                checkoutError?.let {
                    Text(it, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.error)
                }
                if (latest != null && !hasAccess && loadError == null) {
                    if (!latest.available) Text("As assinaturas estão temporariamente indisponíveis.")
                    if (checkoutStatus == "creating") {
                        Text("O Mercado Pago está preparando a página de pagamento.")
                        TextButton(onClick = { revision++ }, enabled = !loading) { Text("Consultar checkout") }
                    }
                    val plans = latest.plans
                        .filter { it.id in setOf("monthly", "yearly") && it.amountCents > 0 && it.months > 0 }
                        .sortedBy { it.id != "monthly" }
                    if (plans.isEmpty() && latest.available) {
                        Text(if (play == null) "Nenhum plano está disponível no momento."
                        else "Nenhum plano está disponível no Google Play para esta conta.")
                    }
                    if (plans.isNotEmpty()) {
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            Icon(Icons.Outlined.Lock, contentDescription = null, Modifier.size(18.dp),
                                tint = MaterialTheme.colorScheme.onPrimaryContainer)
                            Text(
                                if (play == null) "Pagamento pelo Mercado Pago. A renovação é automática e pode ser cancelada no site do SobraAí."
                                else "Pagamento pelo Google Play. A renovação é automática e pode ser cancelada nas suas assinaturas do Google Play.",
                                style = MaterialTheme.typography.bodyMedium,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                        }
                        val monthly = plans.firstOrNull { it.id == "monthly" }
                        for (plan in plans) {
                            PremiumPlanCard(plan, plan.savingsAgainst(monthly), canPurchase, submitting, paymentChannel) {
                                startCheckout(plan)
                            }
                        }
                    }
                }
                if (!hasAccess && (latest != null || loadError != null)) PremiumBenefits(twoColumns)
                TextButton(onClick = onBack) { Text("Minha assinatura") }
            }
        }
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun PremiumPlanCard(
    plan: PremiumPlan,
    savings: Long,
    canPurchase: Boolean,
    submitting: String?,
    paymentChannel: String,
    onSubscribe: () -> Unit,
) {
    val annual = plan.id == "yearly"
    val name = if (annual) "Anual" else "Mensal"
    val colors = MaterialTheme.colorScheme
    PremiumCard(borderColor = if (savings > 0) colors.onPrimaryContainer else colors.outlineVariant) {
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(name, Modifier.semantics { heading() }, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
            if (savings > 0 && plan.currency == "BRL") {
                Surface(shape = RoundedCornerShape(16.dp), color = colors.primaryContainer, contentColor = colors.onPrimaryContainer) {
                    Text("Economize ${formatCurrency(savings / 100.0)}", Modifier.padding(horizontal = 10.dp, vertical = 4.dp),
                        style = MaterialTheme.typography.labelMedium, fontWeight = FontWeight.SemiBold)
                }
            }
        }
        Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(plan.formattedPrice ?: formatCurrency(plan.amountCents / 100.0), style = MaterialTheme.typography.headlineMedium, fontWeight = FontWeight.Bold)
                val interval = when (plan.months) {
                    1 -> "por mês"
                    12 -> "por ano"
                    else -> "a cada ${plan.months} meses"
                }
                Text(interval, Modifier.align(Alignment.CenterVertically),
                    style = MaterialTheme.typography.bodyMedium, color = colors.onSurfaceVariant)
            }
            if (savings > 0) {
                Text("Comparado com 12 pagamentos mensais.",
                    style = MaterialTheme.typography.bodySmall, color = colors.onSurfaceVariant)
            }
        }
        if (canPurchase || submitting != null) {
            SettingsPrimaryButton(
                label = if (submitting == plan.id) "Pagamento pelo $paymentChannel…" else "Assinar plano ${name.lowercase()}",
                onClick = onSubscribe,
                enabled = canPurchase && submitting == null
            )
        }
    }
}
