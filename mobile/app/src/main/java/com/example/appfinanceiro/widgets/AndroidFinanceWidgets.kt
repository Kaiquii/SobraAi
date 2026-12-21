package com.example.appfinanceiro.widgets

import android.app.Activity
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
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import com.example.appfinanceiro.core.widgets.FinanceWidgetSnapshot
import com.example.appfinanceiro.core.widgets.FinanceWidgetSource
import com.example.appfinanceiro.core.widgets.FinanceWidgetStore
import java.io.File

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
            listOf(RemainingSourceWidget::class.java, FinancialSummaryWidget::class.java,
                MonthlyBalancesWidget::class.java, CategoryExpensesWidget::class.java).forEach { provider ->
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
class MonthlyBalancesWidget : FinanceWidgetProvider()
class CategoryExpensesWidget : FinanceWidgetProvider()

internal fun widgetPreferences(context: Context) = context.getSharedPreferences("finance_widget_options", Context.MODE_PRIVATE)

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
        val sourceConfiguration = info.provider.className == RemainingSourceWidget::class.java.name
        val title = when (info.provider.className) {
            RemainingSourceWidget::class.java.name -> "Restante por fonte"
            MonthlyBalancesWidget::class.java.name -> "Restante do mês"
            CategoryExpensesWidget::class.java.name -> "Categorias"
            FinancialSummaryWidget::class.java.name -> "Resumo financeiro"
            else -> { finish(); return }
        }
        if (info.provider.packageName != packageName) { finish(); return }
        val preferences = widgetPreferences(this)
        val padding = (24 * resources.displayMetrics.density).toInt()
        val content = LinearLayout(this).apply { orientation = LinearLayout.VERTICAL; setPadding(padding, padding, padding, padding) }
        content.addView(TextView(this).apply { text = title; textSize = 24f })
        content.addView(TextView(this).apply { text = "Dados do mês atual. Toque no widget para abrir e atualizar o SobraAí."; textSize = 16f })
        val choices = RadioGroup(this)
        sourceChoices = choices
        val restoredSource = savedInstanceState?.getString("widget_source") ?: preferences.getString("source_$id", "salary")
        if (sourceConfiguration) FinanceWidgetSource.entries.forEach { source ->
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
