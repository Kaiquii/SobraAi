package com.example.appfinanceiro.widgets

import android.app.PendingIntent
import android.appwidget.AppWidgetManager
import android.content.Context
import android.content.Intent
import android.text.SpannableString
import android.text.Spanned
import android.text.style.RelativeSizeSpan
import android.view.View
import android.widget.RemoteViews
import br.com.sobraai.app.R
import com.example.appfinanceiro.MainActivity
import com.example.appfinanceiro.core.widgets.FinanceWidgetSnapshot
import java.text.SimpleDateFormat
import java.util.Calendar
import java.util.Locale

internal fun renderFinanceWidget(context: Context, manager: AppWidgetManager, id: Int) {
    val info = manager.getAppWidgetInfo(id) ?: return
    val category = info.provider.className == CategoryExpensesWidget::class.java.name
    val summary = info.provider.className == FinancialSummaryWidget::class.java.name
    val monthly = info.provider.className == MonthlyBalancesWidget::class.java.name
    val layout = when {
        category -> R.layout.widget_categories
        monthly -> R.layout.widget_monthly_balances
        summary -> R.layout.widget_financial_summary
        else -> R.layout.widget_remaining_source
    }
    val views = RemoteViews(context.packageName, layout)
    val snapshot = AndroidFinanceWidgetStore(context).read()
    val calendar = Calendar.getInstance()
    val current = snapshot.belongsTo(calendar.get(Calendar.MONTH) + 1, calendar.get(Calendar.YEAR))
    val showValues = true
    val hasFinance = current && snapshot.status in listOf("ready", "stale")
    val visible = showValues && hasFinance
    val masked = if (hasFinance || snapshot.status == "hidden") "••••" else "—"
    fun amount(value: String?) = if (visible) value?.takeIf(String::isNotBlank) ?: "—" else masked
    fun source(sourceId: String) = snapshot.sources.firstOrNull { it.id == sourceId }
    fun color(negative: Boolean) = context.getColor(if (visible && negative) R.color.widget_negative else R.color.widget_text)
    fun money(viewId: Int, value: String, textColor: Int? = null) {
        val text = SpannableString(value)
        val prefix = value.indexOf("R$")
        if (prefix >= 0) text.setSpan(RelativeSizeSpan(0.82f), prefix, prefix + 2, Spanned.SPAN_EXCLUSIVE_EXCLUSIVE)
        views.setTextViewText(viewId, text)
        if (textColor != null) views.setTextColor(viewId, textColor)
    }
    val month = SimpleDateFormat("MMMM", Locale.forLanguageTag("pt-BR")).format(calendar.time).replaceFirstChar { it.titlecase() }
    if (monthly || (!summary && !category)) {
        views.setTextViewText(R.id.widget_period, month)
        views.setContentDescription(R.id.widget_period, "$month de ${calendar.get(Calendar.YEAR)}")
    }
    var notice = financeNotice(snapshot, current, showValues)
    when {
        monthly -> {
            listOf("salary" to R.id.widget_salary_value, "advance" to R.id.widget_advance_value,
                "extra" to R.id.widget_extra_value, "va" to R.id.widget_va_value, "vr" to R.id.widget_vr_value).forEach { (key, viewId) ->
                val value = source(key)
                money(viewId, amount(value?.remaining), color(value?.negative == true))
            }
        }
        summary -> {
            money(R.id.widget_value, amount(snapshot.available), context.getColor(if (visible && snapshot.availableNegative) R.color.widget_summary_negative else R.color.widget_summary_text))
            money(R.id.widget_income, amount(snapshot.income))
            money(R.id.widget_expense, amount(snapshot.expense))
            val benefits = if (visible) snapshot.excludedBenefits else ""
            views.setTextViewText(R.id.widget_benefits, benefits)
            views.setViewVisibility(R.id.widget_benefits, if (benefits.isBlank()) View.GONE else View.VISIBLE)
        }
        category -> {
            val data = snapshot.categoryData
            val accessible = current && snapshot.status !in listOf("signed_out", "hidden")
            val hasCategories = accessible && data?.status in listOf("ready", "stale")
            val categoryVisible = showValues && hasCategories
            val items = data?.items.orEmpty()
            val rows = listOf(R.id.widget_category_row_0, R.id.widget_category_row_1, R.id.widget_category_row_2)
            val labels = listOf(R.id.widget_category_name_0, R.id.widget_category_name_1, R.id.widget_category_name_2)
            val values = listOf(R.id.widget_category_amount_0, R.id.widget_category_amount_1, R.id.widget_category_amount_2)
            rows.indices.forEach { index ->
                val item = items.getOrNull(index)
                val hidden = !showValues || snapshot.status == "hidden"
                views.setViewVisibility(rows[index], if (hidden || (hasCategories && item != null)) View.VISIBLE else View.GONE)
                views.setTextViewText(labels[index], if (categoryVisible) item?.name.orEmpty() else "••••")
                views.setContentDescription(labels[index], if (categoryVisible) item?.name.orEmpty() else "Categoria oculta")
                money(values[index], if (categoryVisible) item?.amount.orEmpty() else "••••",
                    context.getColor(if (categoryVisible && item?.negative == true) R.color.widget_negative else R.color.widget_text))
            }
            val caption = if (categoryVisible && items.isNotEmpty()) if (items.size == 1) "Maior gasto" else "${items.size} maiores gastos" else ""
            views.setTextViewText(R.id.widget_category_caption, caption)
            views.setViewVisibility(R.id.widget_category_caption, if (caption.isEmpty()) View.GONE else View.VISIBLE)
            notice = when {
                snapshot.status == "signed_out" -> "Entre no SobraAí"
                snapshot.status == "hidden" -> "Valores ocultos no app"
                !current -> "Atualização pendente"
                data?.status == "premium_required" -> "Disponível no Premium"
                data?.status == "checking" -> "Conferindo acesso…"
                !hasCategories -> "Atualização pendente"
                !showValues -> ""
                data?.status == "stale" -> updatedText(data.updatedAt)
                items.isEmpty() -> "Sem gastos neste mês"
                else -> updatedText(data?.updatedAt ?: 0)
            }
        }
        else -> {
            val key = widgetPreferences(context).getString("source_$id", "salary")
            val value = source(key.orEmpty())
            views.setTextViewText(R.id.widget_title, value?.label ?: when (key) {
                "advance" -> "Adiantamento"; "extra" -> "Renda extra"; "va" -> "VA"; "vr" -> "VR"; else -> "Salário"
            })
            money(R.id.widget_value, amount(value?.remaining), color(value?.negative == true))
        }
    }
    views.setTextViewText(R.id.widget_notice, notice)
    views.setViewVisibility(R.id.widget_notice, if (notice.isEmpty()) View.INVISIBLE else View.VISIBLE)
    val open = Intent(context, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TOP)
    views.setOnClickPendingIntent(R.id.widget_content, PendingIntent.getActivity(context, id, open, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE))
    manager.updateAppWidget(id, views)
}

private fun financeNotice(snapshot: FinanceWidgetSnapshot, current: Boolean, showValues: Boolean): String = when {
    snapshot.status == "signed_out" -> "Entre no SobraAí"
    snapshot.status == "hidden" -> "Valores ocultos no app"
    !current || snapshot.status !in listOf("ready", "stale") -> "Atualização pendente"
    !showValues -> ""
    else -> updatedText(snapshot.updatedAt)
}

private fun updatedText(timestamp: Long): String {
    if (timestamp <= 0) return "Atualização pendente"
    val updated = Calendar.getInstance().apply { timeInMillis = timestamp }
    val now = Calendar.getInstance()
    val sameDay = updated.get(Calendar.YEAR) == now.get(Calendar.YEAR) && updated.get(Calendar.DAY_OF_YEAR) == now.get(Calendar.DAY_OF_YEAR)
    return "Atualizado às " + SimpleDateFormat(if (sameDay) "HH:mm" else "dd/MM HH:mm", Locale.forLanguageTag("pt-BR")).format(updated.time)
}
