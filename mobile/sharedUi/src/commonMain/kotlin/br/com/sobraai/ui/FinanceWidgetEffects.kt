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
import com.example.appfinanceiro.core.widgets.WidgetCategoryAccess
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive

@Composable
internal fun rememberFinanceWidgets(services: UiServices): FinanceWidgetController = remember(services) {
    FinanceWidgetController(services.widgets, services.finance::getSummary, ::formatCurrency,
        categories = services.finance::getReportCategories)
}

@Composable
internal fun FinanceWidgetEffects(services: UiServices, widgets: FinanceWidgetController) {
    if (services.widgets === NoFinanceWidgetStore) return
    val token by services.session.token.collectAsState(initial = null)
    val revision by FinanceDataChanges.revision.collectAsState()
    val foregroundRevision by services.controller.foregroundRevision.collectAsState()
    val foreground by services.controller.foregroundActive.collectAsState()
    val hidden = LocalFinancialPrivacy.current.valuesHidden
    val premium by services.controller.premiumAccess.collectAsState()
    val categoryAccess = when {
        premium.isAllowed -> WidgetCategoryAccess.Allowed
        premium is PremiumAccessState.Verified -> WidgetCategoryAccess.Required
        premium is PremiumAccessState.Checking -> WidgetCategoryAccess.Checking
        else -> WidgetCategoryAccess.Unavailable
    }
    LaunchedEffect(token, revision, foregroundRevision, foreground, hidden, categoryAccess) {
        val current = token
        services.widgets.authorize(current.takeUnless { hidden })
        if (current.isNullOrBlank()) { widgets.clear(); return@LaunchedEffect }
        if (hidden) { val date = today(); widgets.hide(date.month, date.year); return@LaunchedEffect }
        if (categoryAccess != WidgetCategoryAccess.Allowed) widgets.restrictCategories(categoryAccess, current)
        if (!foreground) return@LaunchedEffect
        while (isActive) {
            val date = today()
            try { widgets.refresh(current, date.month, date.year, categoryAccess) }
            catch (_: SessionExpiredException) { services.controller.logout("Sua sessão expirou. Entre novamente."); break }
            delay(60_000)
        }
    }
}
