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
    var loadFailed by remember(token) { mutableStateOf(false) }
    var submitting by remember(token) { mutableStateOf<String?>(null) }
    var checkoutError by remember(token) { mutableStateOf<String?>(null) }

    LaunchedEffect(token, revision, foregroundRevision, billing) {
        val account = token ?: return@LaunchedEffect
        loading = true
        loadFailed = false
        try {
            val latest = billing.getOverview(account)
            ensureActive()
            if (services.session.token.first() == account) overview = latest
        } catch (failure: CancellationException) {
            throw failure
        } catch (_: SessionExpiredException) {
            if (services.session.token.first() == account) services.controller.logout("Sua sessão expirou. Entre novamente.")
        } catch (_: Exception) {
            loadFailed = true
        } finally {
            loading = false
        }
    }

    val latest = overview
    val hasAccess = access.isAllowed || latest?.access?.hasAccess == true
    val checkoutStatus = latest?.checkout?.status
    val canPurchase = latest?.available == true && !hasAccess && !loading && !loadFailed &&
        checkoutStatus !in setOf("creating", "active", "paused")

    fun startCheckout(plan: PremiumPlan) {
        val account = token ?: return
        if (!canPurchase || submitting != null) return
        submitting = plan.id
        checkoutError = null
        scope.launch {
            try {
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
                    else -> "Não foi possível abrir o Mercado Pago. Tente novamente."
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
                    loadFailed -> AppDataErrorBanner("Não foi possível consultar os planos.", onRetry = { revision++ })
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
                if (latest != null && !hasAccess) {
                    if (!latest.available) Text("As assinaturas estão temporariamente indisponíveis.")
                    if (checkoutStatus == "creating") {
                        Text("O Mercado Pago está preparando a página de pagamento.")
                        TextButton(onClick = { revision++ }, enabled = !loading) { Text("Consultar checkout") }
                    }
                    val plans = latest.plans
                        .filter { it.id in setOf("monthly", "yearly") && it.amountCents > 0 && it.months > 0 && it.currency == "BRL" }
                        .sortedBy { it.id != "monthly" }
                    if (plans.isEmpty() && latest.available) Text("Nenhum plano está disponível no momento.")
                    if (plans.isNotEmpty()) {
                        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            Icon(Icons.Outlined.Lock, contentDescription = null, Modifier.size(18.dp),
                                tint = MaterialTheme.colorScheme.onPrimaryContainer)
                            Text(
                                "Pagamento pelo Mercado Pago. A renovação é automática e pode ser cancelada em Minha assinatura no site do SobraAí.",
                                style = MaterialTheme.typography.bodyMedium,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                        }
                        val monthly = plans.firstOrNull { it.id == "monthly" }
                        for (plan in plans) {
                            PremiumPlanCard(plan, plan.savingsAgainst(monthly), canPurchase, submitting) {
                                startCheckout(plan)
                            }
                        }
                    }
                    PremiumBenefits(twoColumns)
                }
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
    onSubscribe: () -> Unit,
) {
    val annual = plan.id == "yearly"
    val name = if (annual) "Anual" else "Mensal"
    val colors = MaterialTheme.colorScheme
    PremiumCard(borderColor = if (savings > 0) colors.onPrimaryContainer else colors.outlineVariant) {
        FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(name, Modifier.semantics { heading() }, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
            if (savings > 0) {
                Surface(shape = RoundedCornerShape(16.dp), color = colors.primaryContainer, contentColor = colors.onPrimaryContainer) {
                    Text("Economize ${formatCurrency(savings / 100.0)}", Modifier.padding(horizontal = 10.dp, vertical = 4.dp),
                        style = MaterialTheme.typography.labelMedium, fontWeight = FontWeight.SemiBold)
                }
            }
        }
        Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
            FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(formatCurrency(plan.amountCents / 100.0), style = MaterialTheme.typography.headlineMedium, fontWeight = FontWeight.Bold)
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
                label = if (submitting == plan.id) "Abrindo Mercado Pago…" else "Assinar plano ${name.lowercase()}",
                onClick = onSubscribe,
                enabled = canPurchase && submitting == null
            )
        }
    }
}
