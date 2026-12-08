package br.com.sobraai.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp

internal enum class PremiumArea(val title: String, val benefit: String) {
    Reports("Relatórios", "Com o Premium, você pode analisar seus gastos, comparar períodos e exportar relatórios."),
    Commitments("Compromissos parcelados", "Com o Premium, você pode consultar quanto dos próximos meses já está comprometido com parcelas."),
    Patrimony("Patrimônio", "Com o Premium, você pode acompanhar seu FGTS e gerenciar seus investimentos."),
    Assistant("Assistente de IA", "Com o Premium, você pode conversar com o Assistente para entender e organizar suas finanças.")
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
    onRetry: () -> Unit
) {
    val colors = MaterialTheme.colorScheme
    val error = access == PremiumAccessState.Unavailable
    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = colors.background,
        titleContentColor = colors.onBackground,
        textContentColor = colors.onBackground,
        title = { Text("${area.title} · Premium", fontWeight = FontWeight.Bold) },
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
            TextButton(onClick = if (error) onRetry else onDismiss) {
                Text(if (error) "Tentar novamente" else "Fechar")
            }
        },
        dismissButton = if (error) ({ TextButton(onClick = onDismiss) { Text("Fechar") } }) else null
    )
}
