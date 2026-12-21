package br.com.sobraai.ui

import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import br.com.sobraai.ui.runtime.UiServices
import com.example.appfinanceiro.core.data.FinanceDataChanges
import com.example.appfinanceiro.core.data.SessionExpiredException
import com.example.appfinanceiro.core.designsystem.components.LocalFinancialPrivacy
import com.example.appfinanceiro.core.widgets.FinanceWidgetController
import com.example.appfinanceiro.core.widgets.NoFinanceWidgetStore
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive

@Composable
internal fun rememberFinanceWidgets(services: UiServices): FinanceWidgetController = remember(services) {
    FinanceWidgetController(services.widgets, services.finance::getSummary, ::formatCurrency)
}

@Composable
internal fun FinanceWidgetEffects(services: UiServices, widgets: FinanceWidgetController) {
    if (services.widgets === NoFinanceWidgetStore) return
    val token by services.session.token.collectAsState(initial = null)
    val revision by FinanceDataChanges.revision.collectAsState()
    val foregroundRevision by services.controller.foregroundRevision.collectAsState()
    val foreground by services.controller.foregroundActive.collectAsState()
    val hidden = LocalFinancialPrivacy.current.valuesHidden
    LaunchedEffect(token, revision, foregroundRevision, foreground, hidden) {
        val current = token
        if (current.isNullOrBlank()) { widgets.clear(); return@LaunchedEffect }
        if (hidden) { val date = today(); widgets.hide(date.month, date.year); return@LaunchedEffect }
        if (!foreground) return@LaunchedEffect
        while (isActive) {
            val date = today()
            try { widgets.refresh(current, date.month, date.year) }
            catch (_: SessionExpiredException) { services.controller.logout("Sua sessão expirou. Entre novamente."); break }
            delay(60_000)
        }
    }
}
