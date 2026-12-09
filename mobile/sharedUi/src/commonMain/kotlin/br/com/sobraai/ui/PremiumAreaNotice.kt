package br.com.sobraai.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.AccountBalanceWallet
import androidx.compose.material.icons.outlined.AutoAwesome
import androidx.compose.material.icons.outlined.CalendarToday
import androidx.compose.material.icons.outlined.Diamond
import androidx.compose.material.icons.outlined.PieChart
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp

internal enum class PremiumArea(
    val title: String,
    val benefit: String,
    val icon: ImageVector,
    val benefitTitle: String = title
) {
    Reports(
        "Relatórios",
        "Veja onde mais gasta, compare períodos e exporte seus relatórios.",
        Icons.Outlined.PieChart,
        "Relatórios e exportações"
    ),
    Commitments(
        "Compromissos parcelados",
        "Saiba quanto do orçamento dos próximos meses já está comprometido com parcelas.",
        Icons.Outlined.CalendarToday
    ),
    Patrimony(
        "Patrimônio",
        "Acompanhe seu FGTS e seus investimentos no mesmo lugar.",
        Icons.Outlined.AccountBalanceWallet
    ),
    Assistant(
        "Assistente de IA",
        "Tire dúvidas sobre suas finanças e organize seus gastos em uma conversa.",
        Icons.Outlined.AutoAwesome
    )
}

internal val Screen.premiumArea: PremiumArea?
    get() = when (this) {
        Screen.Reports -> PremiumArea.Reports
        Screen.Commitments -> PremiumArea.Commitments
        Screen.Patrimony -> PremiumArea.Patrimony
        Screen.Assistant -> PremiumArea.Assistant
        else -> null
    }

internal fun visibleScreen(screen: Screen, parent: Screen, access: PremiumAccessState): Screen = when {
    screen.premiumArea == null || access.isAllowed -> screen
    screen != Screen.Reports && parent.premiumArea == null -> parent
    else -> Screen.Home
}

@Composable
internal fun PremiumAreaNotice(
    area: PremiumArea,
    access: PremiumAccessState,
    onDismiss: () -> Unit,
    onRetry: () -> Unit,
    onViewBenefits: (() -> Unit)?
) {
    val colors = MaterialTheme.colorScheme
    val error = access == PremiumAccessState.Unavailable
    val viewBenefits = onViewBenefits?.takeIf { access.showPremiumIndicator }
    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = colors.background,
        titleContentColor = colors.onBackground,
        textContentColor = colors.onBackground,
        icon = { Icon(Icons.Outlined.Diamond, contentDescription = null, tint = colors.onPrimaryContainer) },
        title = { Text(area.title, fontWeight = FontWeight.Bold) },
        text = {
            Column(Modifier.verticalScroll(rememberScrollState()), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                when (access) {
                    PremiumAccessState.Checking -> {
                        AppLoadingIndicator()
                        Text("Verificando seu acesso Premium…")
                    }
                    PremiumAccessState.Unavailable -> Text("Não foi possível verificar seu acesso Premium. Tente novamente.")
                    is PremiumAccessState.Verified -> Text(area.benefit)
                }
            }
        },
        confirmButton = {
            when {
                error -> TextButton(onClick = onRetry) { Text("Tentar novamente") }
                viewBenefits != null -> TextButton(onClick = viewBenefits) { Text("Ver benefícios") }
                else -> TextButton(onClick = onDismiss) { Text("Fechar") }
            }
        },
        dismissButton = if (error || viewBenefits != null) ({ TextButton(onClick = onDismiss) { Text("Fechar") } }) else null
    )
}
