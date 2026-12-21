package com.example.appfinanceiro.widgets

import android.app.Activity
import android.app.PendingIntent
import android.appwidget.AppWidgetManager
import android.appwidget.AppWidgetProvider
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.util.AtomicFile
import android.view.View
import android.widget.Button
import android.widget.CheckBox
import android.widget.LinearLayout
import android.widget.RadioButton
import android.widget.RadioGroup
import android.widget.ScrollView
import android.widget.TextView
import android.widget.RemoteViews
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import br.com.sobraai.app.R
import com.example.appfinanceiro.MainActivity
import com.example.appfinanceiro.core.widgets.FinanceWidgetSnapshot
import com.example.appfinanceiro.core.widgets.FinanceWidgetSource
import com.example.appfinanceiro.core.widgets.FinanceWidgetStore
import java.io.File
import java.text.SimpleDateFormat
import java.util.Calendar
import java.util.Date
import java.util.Locale

class AndroidFinanceWidgetStore(context: Context) : FinanceWidgetStore {
    private val app = context.applicationContext
    private val file = AtomicFile(File(app.noBackupFilesDir, "finance_widgets.json"))

    override fun write(snapshot: FinanceWidgetSnapshot) {
        try {
            val stream = file.startWrite()
            try {
                stream.write(snapshot.encode().toByteArray(Charsets.UTF_8))
                file.finishWrite(stream)
            } catch (error: Exception) {
                file.failWrite(stream)
                throw error
            }
        } catch (_: Exception) {
            file.delete()
        }
        updateAll(app)
    }

    fun read(): FinanceWidgetSnapshot = try {
        FinanceWidgetSnapshot.decode(file.openRead().bufferedReader().use { it.readText() })
    } catch (_: Exception) { FinanceWidgetSnapshot() }

    companion object {
        fun updateAll(context: Context) {
            val manager = AppWidgetManager.getInstance(context)
            listOf(RemainingSourceWidget::class.java, FinancialSummaryWidget::class.java).forEach { provider ->
                manager.getAppWidgetIds(ComponentName(context, provider)).forEach { renderFinanceWidget(context, manager, it) }
            }
        }
    }
}

open class FinanceWidgetProvider : AppWidgetProvider() {
    override fun onUpdate(context: Context, manager: AppWidgetManager, ids: IntArray) {
        ids.forEach { renderFinanceWidget(context, manager, it) }
    }

    override fun onAppWidgetOptionsChanged(context: Context, manager: AppWidgetManager, id: Int, options: Bundle) {
        renderFinanceWidget(context, manager, id)
    }

    override fun onDeleted(context: Context, ids: IntArray) {
        widgetPreferences(context).edit().apply {
            ids.forEach { remove("source_$it"); remove("visible_$it") }
        }.apply()
    }
}

class RemainingSourceWidget : FinanceWidgetProvider()
class FinancialSummaryWidget : FinanceWidgetProvider()

private fun widgetPreferences(context: Context) = context.getSharedPreferences("finance_widget_options", Context.MODE_PRIVATE)

internal fun renderFinanceWidget(context: Context, manager: AppWidgetManager, id: Int) {
    val info = manager.getAppWidgetInfo(id) ?: return
    val summary = info.provider.className == FinancialSummaryWidget::class.java.name
    val snapshot = AndroidFinanceWidgetStore(context).read()
    val preferences = widgetPreferences(context)
    val source = FinanceWidgetSource.entries.firstOrNull { it.id == preferences.getString("source_$id", "salary") }
        ?: FinanceWidgetSource.Salary
    val calendar = Calendar.getInstance()
    val currentPeriod = snapshot.belongsTo(calendar.get(Calendar.MONTH) + 1, calendar.get(Calendar.YEAR))
    val hasData = currentPeriod && snapshot.status in listOf("ready", "stale")
    val visible = hasData && preferences.getBoolean("visible_$id", false)
    val unavailable = if (hasData || snapshot.status == "hidden") "••••" else "—"
    val views = RemoteViews(context.packageName, if (summary) R.layout.widget_financial_summary else R.layout.widget_remaining_source)
    val title = if (summary) "Resumo financeiro" else "Restante · ${source.label}"
    views.setTextViewText(R.id.widget_title, title)
    val value = if (summary) snapshot.available else snapshot.sources.firstOrNull { it.id == source.id }?.remaining
    views.setTextViewText(R.id.widget_value, if (visible) value ?: "—" else unavailable)
    val negative = if (summary) snapshot.availableNegative else snapshot.sources.firstOrNull { it.id == source.id }?.negative == true
    views.setTextColor(R.id.widget_value, context.getColor(if (visible && negative) R.color.widget_negative else R.color.widget_accent))
    val month = if (currentPeriod) "%02d/%04d".format(snapshot.month, snapshot.year) else "Mês atual"
    views.setTextViewText(R.id.widget_period, month)
    val time = if (snapshot.updatedAt > 0) SimpleDateFormat("dd/MM HH:mm", Locale.forLanguageTag("pt-BR")).format(Date(snapshot.updatedAt)) else ""
    val stale = snapshot.status == "stale" || System.currentTimeMillis() - snapshot.updatedAt > 3_600_000
    val status = when {
        snapshot.status == "signed_out" -> "Entre no SobraAí para visualizar"
        snapshot.status == "hidden" -> "Valores ocultos no aplicativo"
        !hasData -> "Abra o SobraAí para atualizar"
        !preferences.getBoolean("visible_$id", false) -> "Valores ocultos · $time"
        stale -> "Dados de $time · abra para atualizar"
        else -> "Atualizado em $time"
    }
    views.setTextViewText(R.id.widget_status, status)
    if (summary) {
        views.setTextViewText(R.id.widget_totals, if (visible) "Recebido ${snapshot.income} · Gasto ${snapshot.expense}" else "Recebido $unavailable · Gasto $unavailable")
        val text = FinanceWidgetSource.entries.joinToString("\n") { item ->
            val amount = if (visible) snapshot.sources.firstOrNull { it.id == item.id }?.remaining ?: "—" else unavailable
            "${item.label}: $amount"
        }
        views.setTextViewText(R.id.widget_sources, text)
        views.setTextViewText(R.id.widget_benefits, if (visible) snapshot.excludedBenefits else "")
        views.setViewVisibility(R.id.widget_benefits, if (visible && snapshot.excludedBenefits.isNotEmpty()) View.VISIBLE else View.GONE)
    }
    val open = Intent(context, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TOP)
    views.setOnClickPendingIntent(R.id.widget_content, PendingIntent.getActivity(context, id, open, PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE))
    manager.updateAppWidget(id, views)
}

class FinanceWidgetConfigurationActivity : Activity() {
    private lateinit var sourceChoices: RadioGroup
    private lateinit var showValues: CheckBox

    override fun onSaveInstanceState(outState: Bundle) {
        if (::sourceChoices.isInitialized && ::showValues.isInitialized) {
            val source = sourceChoices.findViewById<RadioButton>(sourceChoices.checkedRadioButtonId)?.tag as? String ?: "salary"
            outState.putString("widget_source", source)
            outState.putBoolean("widget_show_values", showValues.isChecked)
        }
        super.onSaveInstanceState(outState)
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setResult(RESULT_CANCELED)
        val id = intent.getIntExtra(AppWidgetManager.EXTRA_APPWIDGET_ID, AppWidgetManager.INVALID_APPWIDGET_ID)
        val manager = AppWidgetManager.getInstance(this)
        val info = manager.getAppWidgetInfo(id)
        if (id == AppWidgetManager.INVALID_APPWIDGET_ID || info == null) { finish(); return }
        val summary = info.provider.className == FinancialSummaryWidget::class.java.name
        val preferences = widgetPreferences(this)
        val padding = (24 * resources.displayMetrics.density).toInt()
        val content = LinearLayout(this).apply { orientation = LinearLayout.VERTICAL; setPadding(padding, padding, padding, padding) }
        content.addView(TextView(this).apply { text = if (summary) "Resumo financeiro" else "Restante por fonte"; textSize = 24f })
        content.addView(TextView(this).apply { text = "Dados do mês atual. Toque no widget para abrir e atualizar o SobraAí."; textSize = 16f })
        val choices = RadioGroup(this)
        sourceChoices = choices
        val restoredSource = savedInstanceState?.getString("widget_source") ?: preferences.getString("source_$id", "salary")
        if (!summary) FinanceWidgetSource.entries.forEach { source ->
            choices.addView(RadioButton(this).apply {
                this.id = View.generateViewId()
                tag = source.id
                text = source.label
                isChecked = restoredSource == source.id
            })
        }
        content.addView(choices)
        val visible = CheckBox(this).apply {
            text = "Mostrar valores na tela inicial"
            isChecked = if (savedInstanceState?.containsKey("widget_show_values") == true)
                savedInstanceState.getBoolean("widget_show_values") else preferences.getBoolean("visible_$id", false)
        }
        showValues = visible
        content.addView(visible)
        content.addView(Button(this).apply {
            text = "Salvar widget"
            setOnClickListener {
                val selected = choices.findViewById<RadioButton>(choices.checkedRadioButtonId)?.tag as? String ?: "salary"
                preferences.edit().putString("source_$id", selected).putBoolean("visible_$id", visible.isChecked).apply()
                renderFinanceWidget(this@FinanceWidgetConfigurationActivity, manager, id)
                setResult(RESULT_OK, Intent().putExtra(AppWidgetManager.EXTRA_APPWIDGET_ID, id))
                finish()
            }
        })
        content.addView(Button(this).apply { text = "Cancelar"; setOnClickListener { finish() } })
        val scroll = ScrollView(this).apply { addView(content) }
        ViewCompat.setOnApplyWindowInsetsListener(scroll) { view, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            view.setPadding(bars.left, bars.top, bars.right, bars.bottom)
            insets
        }
        setContentView(scroll)
        ViewCompat.requestApplyInsets(scroll)
    }
}
