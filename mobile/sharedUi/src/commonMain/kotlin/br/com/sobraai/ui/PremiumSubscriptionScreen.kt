package br.com.sobraai.ui

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.Diamond
import androidx.compose.material.icons.outlined.VerifiedUser
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import br.com.sobraai.ui.runtime.Locale
import br.com.sobraai.ui.runtime.SimpleDateFormat
import com.example.appfinanceiro.core.designsystem.components.AppDataErrorBanner
import com.example.appfinanceiro.core.designsystem.components.StandardBottomBar
import com.example.appfinanceiro.core.designsystem.theme.BackgroundDark
import com.example.appfinanceiro.core.designsystem.theme.expenseDetailBlock
import com.example.appfinanceiro.core.network.PremiumAccess
import com.example.appfinanceiro.core.network.PremiumSubscription
import com.example.appfinanceiro.feature.perfil.components.SettingsPrimaryButton
import com.example.appfinanceiro.feature.perfil.components.SettingsTopBar
import kotlin.time.Instant

internal val PremiumAccess.accessTitle: String
    get() = when (source) {
        "admin" -> "Acesso de administrador"
        "courtesy" -> "Cortesia permanente"
        "subscription" -> "Assinatura Premium"
        else -> if (hasAccess) "Acesso Premium" else "Plano gratuito"
    }

internal val PremiumAccess.accessDescription: String?
    get() = when (source) {
        "admin" -> "Sua conta tem acesso a todos os recursos do SobraAí, incluindo o Premium."
        "courtesy" -> "Sua cortesia libera todos os recursos Premium."
        else -> null
    }

internal val PremiumSubscription.hasDisplayableDetails: Boolean
    get() = status != "pending" && (status != "canceled" || paidUntil != null)

internal val PremiumAccess.canSubscribe: Boolean
    get() {
        val current = subscription
        return !hasAccess && current?.status !in setOf("active", "paused", "grace_period") &&
            !(current?.provider == "google_play" && current.status == "pending")
    }

private val subscriptionLabels = mapOf(
    "active" to "Ativa",
    "grace_period" to "Em período de tolerância",
    "expired" to "Encerrada",
    "paused" to "Pausada",
    "canceled" to "Renovação cancelada",
    "rejected" to "Pagamento recusado",
    "past_due" to "Pagamento em atraso",
    "refunded" to "Pagamento estornado",
    "charged_back" to "Pagamento em contestação",
    "disputed" to "Pagamento em contestação"
)

@Composable
internal fun PremiumSubscriptionScreen(
    access: PremiumAccessState,
    onBack: () -> Unit,
    onRetry: () -> Unit,
    onNavigate: (Int) -> Unit,
    onAdd: () -> Unit,
    onSubscribe: (() -> Unit)? = null,
    onManageGooglePlay: () -> Unit = {},
) {
    Scaffold(
        containerColor = MaterialTheme.colorScheme.background,
        topBar = { SettingsTopBar("Minha assinatura", onBack) },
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
            modifier = Modifier.fillMaxSize().padding(padding).consumeWindowInsets(padding),
            contentAlignment = Alignment.TopCenter
        ) {
            val twoColumns = maxWidth >= 640.dp
            Column(
                modifier = Modifier.widthIn(max = 768.dp).fillMaxWidth()
                    .verticalScroll(rememberScrollState()).padding(16.dp),
                verticalArrangement = Arrangement.spacedBy(16.dp)
            ) {
                when (access) {
                    PremiumAccessState.Checking -> Row(
                        horizontalArrangement = Arrangement.spacedBy(8.dp),
                        verticalAlignment = Alignment.CenterVertically
                    ) {
                        AppLoadingIndicator()
                        Text("Consultando seu acesso…", style = MaterialTheme.typography.bodyMedium)
                    }
                    PremiumAccessState.Unavailable -> AppDataErrorBanner(
                        "Não foi possível consultar seu acesso.", onRetry = onRetry
                    )
                    is PremiumAccessState.Verified -> {
                        PremiumAccessCard(access.access, onSubscribe, onManageGooglePlay)
                        if (access.showPremiumIndicator) PremiumBenefits(twoColumns)
                    }
                }
            }
        }
    }
}

@Composable
private fun PremiumAccessCard(access: PremiumAccess, onSubscribe: (() -> Unit)?, onManageGooglePlay: () -> Unit) {
    val colors = MaterialTheme.colorScheme
    PremiumCard(borderColor = colors.outlineVariant) {
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            if (access.source == "admin") {
                val adminAccent = if (colors.background == BackgroundDark) Color(0xFFFFB74D) else Color(0xFF955000)
                PremiumIcon(Icons.Outlined.VerifiedUser, 40.dp, 21.dp, adminAccent, adminAccent.copy(alpha = 0.15f))
            }
            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(access.accessTitle, Modifier.semantics { heading() }, style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.SemiBold)
                access.accessDescription?.let { description ->
                    Text(description, style = MaterialTheme.typography.bodyMedium, color = colors.onSurfaceVariant)
                }
            }
        }
        access.subscription?.takeIf { it.hasDisplayableDetails }?.let { subscription ->
            HorizontalDivider(color = colors.outlineVariant)
            SubscriptionDetails(subscription)
            if (subscription.provider == "google_play" && subscription.status != "expired") {
                androidx.compose.material3.TextButton(onClick = onManageGooglePlay) { Text("Gerenciar no Google Play") }
            }
        }
        val current = access.subscription
        if (current?.provider == "google_play" && current.status == "pending") {
            Text("Pagamento pendente no Google Play.", color = colors.onSurfaceVariant)
        }
        if (access.canSubscribe && onSubscribe != null) {
            SettingsPrimaryButton(label = "Ver planos e preços", onClick = onSubscribe)
        }
    }
}

@Composable
private fun SubscriptionDetails(subscription: PremiumSubscription) {
    val planLabel = when (subscription.plan) {
        "monthly" -> "Mensal"
        "yearly" -> "Anual"
        else -> subscription.plan
    }
    Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            SubscriptionField("Plano", planLabel, Modifier.weight(1f))
            SubscriptionField("Status", subscriptionLabels[subscription.status] ?: subscription.status,
                Modifier.weight(1f))
        }
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            val provider = when (subscription.provider) {
                "mercado_pago" -> "Mercado Pago"
                "google_play" -> "Google Play"
                else -> subscription.provider
            }
            SubscriptionField("Canal de cobrança", provider, Modifier.weight(1f))
            SubscriptionField("Fim do período pago", paidUntilLabel(subscription.paidUntil), Modifier.weight(1f))
        }
    }
}

private fun paidUntilLabel(value: String?): String {
    if (value == null) return "Sem período pago"
    val instant = try {
        Instant.parse(value)
    } catch (_: IllegalArgumentException) {
        return "Data indisponível"
    }
    return SimpleDateFormat("dd/MM/yyyy, HH:mm", Locale("pt", "BR")).format(instant.toEpochMilliseconds())
}

@Composable
private fun SubscriptionField(label: String, value: String, modifier: Modifier = Modifier) {
    Column(modifier) {
        Text(label, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        Text(value, style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.SemiBold)
    }
}

@Composable
internal fun PremiumBenefits(twoColumns: Boolean) {
    val colors = MaterialTheme.colorScheme
    PremiumCard(borderColor = colors.onPrimaryContainer.copy(alpha = 0.28f)) {
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp), verticalAlignment = Alignment.CenterVertically) {
            Icon(Icons.Outlined.Diamond, contentDescription = null, modifier = Modifier.size(22.dp),
                tint = colors.onPrimaryContainer)
            Text("O que o Premium libera", Modifier.semantics { heading() },
                fontSize = 18.sp, fontWeight = FontWeight.SemiBold)
        }
        Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
            val columns = if (twoColumns) 2 else 1
            PremiumArea.entries.chunked(columns).forEach { row ->
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    row.forEach { area -> BenefitTile(area, Modifier.weight(1f)) }
                    if (row.size < columns) Spacer(Modifier.weight(1f))
                }
            }
        }
    }
}

@Composable
private fun BenefitTile(area: PremiumArea, modifier: Modifier = Modifier) {
    val colors = MaterialTheme.colorScheme
    Surface(modifier, shape = RoundedCornerShape(6.dp), color = colors.expenseDetailBlock) {
        Row(Modifier.padding(12.dp), horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            PremiumIcon(area.icon, 36.dp, 19.dp, colors.onPrimaryContainer, colors.primaryContainer)
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(area.benefitTitle, Modifier.semantics { heading() }, style = MaterialTheme.typography.bodyMedium,
                    fontWeight = FontWeight.SemiBold)
                Text(area.benefit, style = MaterialTheme.typography.bodyMedium, color = colors.onSurfaceVariant)
            }
        }
    }
}

@Composable
private fun PremiumIcon(icon: ImageVector, size: Dp, iconSize: Dp, color: Color, background: Color) {
    Surface(shape = RoundedCornerShape(6.dp), color = background, contentColor = color) {
        Box(Modifier.size(size), contentAlignment = Alignment.Center) {
            Icon(icon, contentDescription = null, modifier = Modifier.size(iconSize))
        }
    }
}

@Composable
internal fun PremiumCard(borderColor: Color, content: @Composable ColumnScope.() -> Unit) {
    val colors = MaterialTheme.colorScheme
    Surface(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(8.dp),
        border = BorderStroke(1.dp, borderColor),
        color = colors.surface,
        contentColor = colors.onSurface
    ) {
        Column(Modifier.padding(20.dp), verticalArrangement = Arrangement.spacedBy(16.dp), content = content)
    }
}
