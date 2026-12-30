package com.example.appfinanceiro.widgets

import android.app.Activity
import android.appwidget.AppWidgetManager
import android.appwidget.AppWidgetProvider
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.os.Bundle
import android.util.AtomicFile
import android.widget.Button
import android.widget.LinearLayout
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

    override fun authorize(sessionToken: String?) { AndroidWidgetSync.authorize(app, sessionToken) }

    override fun write(snapshot: FinanceWidgetSnapshot) = synchronized(AndroidWidgetSync.stateLock) {
        AndroidWidgetSync.cacheRevision++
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
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setResult(RESULT_CANCELED)
        val id = intent.getIntExtra(AppWidgetManager.EXTRA_APPWIDGET_ID, AppWidgetManager.INVALID_APPWIDGET_ID)
        val manager = AppWidgetManager.getInstance(this)
        val info = manager.getAppWidgetInfo(id)
        if (id == AppWidgetManager.INVALID_APPWIDGET_ID || info == null || info.provider.packageName != packageName) {
            finish()
            return
        }
        fun save(source: String) {
            widgetPreferences(this).edit().putString("source_$id", source).putBoolean("visible_$id", true).apply()
            renderFinanceWidget(this, manager, id)
            setResult(RESULT_OK, Intent().putExtra(AppWidgetManager.EXTRA_APPWIDGET_ID, id))
            finish()
        }
        if (info.provider.className != RemainingSourceWidget::class.java.name) {
            save("salary")
            return
        }
        fun dp(value: Int) = (value * resources.displayMetrics.density).toInt()
        val content = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setPadding(dp(24), dp(32), dp(24), dp(24))
            setBackgroundColor(getColor(br.com.sobraai.app.R.color.widget_background))
        }
        fun heading(value: String, size: Float) = TextView(this).apply {
            text = value
            textSize = size
            setTextColor(getColor(br.com.sobraai.app.R.color.widget_text))
            setPadding(0, 0, 0, dp(16))
        }
        content.addView(heading("Qual saldo você quer acompanhar?", 26f))
        content.addView(heading("Toque em uma fonte para adicionar o widget.", 16f))
        FinanceWidgetSource.entries.forEach { source ->
            content.addView(Button(this).apply {
                text = source.label
                textSize = 18f
                isAllCaps = false
                gravity = android.view.Gravity.CENTER_VERTICAL or android.view.Gravity.START
                setPadding(dp(20), 0, dp(20), 0)
                setTextColor(getColor(br.com.sobraai.app.R.color.widget_text))
                background = android.graphics.drawable.GradientDrawable().apply {
                    setColor(getColor(br.com.sobraai.app.R.color.widget_band))
                    cornerRadius = dp(18).toFloat()
                }
                backgroundTintList = null
                minHeight = dp(64)
                layoutParams = LinearLayout.LayoutParams(-1, -2).apply { bottomMargin = dp(12) }
                setOnClickListener { save(source.id) }
            })
        }
        val scroll = ScrollView(this).apply {
            addView(content)
            setBackgroundColor(getColor(br.com.sobraai.app.R.color.widget_background))
        }
        ViewCompat.setOnApplyWindowInsetsListener(scroll) { view, insets ->
            val bars = insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            view.setPadding(bars.left, bars.top, bars.right, bars.bottom)
            insets
        }
        setContentView(scroll)
        ViewCompat.requestApplyInsets(scroll)
    }
}
