package com.example.appfinanceiro.core.widgets

import com.example.appfinanceiro.core.data.SessionExpiredException
import com.example.appfinanceiro.core.data.ApiResponseException
import com.example.appfinanceiro.core.network.CategoryReportResponse
import com.example.appfinanceiro.core.network.SummaryResponse
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import kotlin.time.Clock

interface FinanceWidgetStore {
    fun authorize(sessionToken: String?) = Unit
    fun write(snapshot: FinanceWidgetSnapshot)
}

object NoFinanceWidgetStore : FinanceWidgetStore {
    override fun write(snapshot: FinanceWidgetSnapshot) = Unit
}

enum class FinanceWidgetSource(val id: String, val label: String) {
    Salary("salary", "Salário"), Advance("advance", "Adiantamento"),
    Extra("extra", "Renda extra"), Food("va", "VA"), Meal("vr", "VR")
}

@Serializable
data class FinanceWidgetSourceValue(val id: String, val label: String, val remaining: String, val negative: Boolean)

enum class WidgetCategoryAccess { Allowed, Checking, Required, Unavailable }

@Serializable
data class FinanceWidgetCategoryValue(val id: Int, val name: String, val amount: String, val negative: Boolean)

@Serializable
data class FinanceWidgetCategories(
    val status: String = "unavailable",
    val updatedAt: Long = 0,
    val items: List<FinanceWidgetCategoryValue> = emptyList()
)

@Serializable
data class FinanceWidgetSnapshot(
    val version: Int = 1,
    val status: String = "signed_out",
    val month: Int = 0,
    val year: Int = 0,
    val updatedAt: Long = 0,
    val available: String = "",
    val availableNegative: Boolean = false,
    val income: String = "",
    val expense: String = "",
    val excludedBenefits: String = "",
    val sources: List<FinanceWidgetSourceValue> = emptyList(),
    val categoryData: FinanceWidgetCategories? = null
) {
    fun encode(): String = codec.encodeToString(serializer(), this)

    fun belongsTo(month: Int, year: Int): Boolean = this.month == month && this.year == year

    companion object {
        private val codec = Json { encodeDefaults = true; ignoreUnknownKeys = true }
        fun decode(value: String?): FinanceWidgetSnapshot = try {
            value?.let { codec.decodeFromString(serializer(), it) }?.takeIf { it.version == 1 }
                ?: FinanceWidgetSnapshot()
        } catch (_: Exception) { FinanceWidgetSnapshot() }
    }
}

class FinanceWidgetController(
    private val store: FinanceWidgetStore,
    private val summary: suspend (String, Int, Int) -> SummaryResponse,
    private val money: (Double) -> String,
    private val now: () -> Long = { Clock.System.now().toEpochMilliseconds() },
    private val categories: (suspend (String, Int, Int) -> List<CategoryReportResponse>)? = null
) {
    private var generation = 0L
    private var owner: String? = null
    private var last: FinanceWidgetSnapshot? = null

    fun clear() {
        generation++
        owner = null
        last = null
        store.write(FinanceWidgetSnapshot())
    }

    fun hide(month: Int, year: Int) {
        generation++
        last = null
        store.write(FinanceWidgetSnapshot(status = "hidden", month = month, year = year))
    }

    fun restrictCategories(access: WidgetCategoryAccess, token: String? = null) {
        generation++
        if (token != null && owner != token) { clear(); return }
        val current = last ?: return
        publish(current.copy(categoryData = FinanceWidgetCategories(status = access.status)))
    }

    private val WidgetCategoryAccess.status: String get() = when (this) {
        WidgetCategoryAccess.Allowed -> "unavailable"
        WidgetCategoryAccess.Checking -> "checking"
        WidgetCategoryAccess.Required -> "premium_required"
        WidgetCategoryAccess.Unavailable -> "unavailable"
    }

    private fun publish(snapshot: FinanceWidgetSnapshot) {
        store.write(snapshot)
        last = snapshot
    }

    suspend fun refresh(token: String, month: Int, year: Int, categoryAccess: WidgetCategoryAccess = WidgetCategoryAccess.Allowed) {
        if (token.isBlank()) { clear(); return }
        if (owner != token) { clear(); owner = token }
        val request = ++generation
        if (last?.belongsTo(month, year) == false) last = null
        if (categories != null && categoryAccess != WidgetCategoryAccess.Allowed) {
            last?.let { publish(it.copy(categoryData = FinanceWidgetCategories(status = categoryAccess.status))) }
        }
        try {
            val data = summary(token, month, year)
            currentCoroutineContext().ensureActive()
            if (request != generation) return
            require(data.month == month && data.year == year)
            val amounts = listOf(data.restante_salario, data.restante_adiantamento, data.restante_renda_extra,
                data.restante_va, data.restante_vr)
            require((amounts + listOf(data.total_geral_disponivel, data.total_income, data.total_expense)).all { it.isFinite() })
            val excluded = listOfNotNull("VA".takeIf { data.exclude_va_from_available }, "VR".takeIf { data.exclude_vr_from_available })
            val next = FinanceWidgetSnapshot(status = "ready", month = month, year = year, updatedAt = now(),
                available = money(data.total_geral_disponivel), availableNegative = data.total_geral_disponivel < 0,
                income = money(data.total_income).removeSuffix(",00"), expense = money(data.total_expense).removeSuffix(",00"),
                excludedBenefits = if (excluded.isEmpty()) "" else "Disponível sem ${excluded.joinToString(" e ")}",
                categoryData = if (categoryAccess == WidgetCategoryAccess.Allowed) last?.categoryData
                    else FinanceWidgetCategories(status = categoryAccess.status),
                sources = FinanceWidgetSource.entries.zip(amounts) { source, amount ->
                    FinanceWidgetSourceValue(source.id, source.label, money(amount), amount < 0)
                })
            publish(next)
        } catch (cancel: CancellationException) { throw cancel }
        catch (expired: SessionExpiredException) {
            currentCoroutineContext().ensureActive()
            if (request != generation) return
            clear()
            throw expired
        } catch (_: Exception) {
            currentCoroutineContext().ensureActive()
            if (request != generation) return
            publish(last?.takeIf { it.status in listOf("ready", "stale") }?.copy(status = "stale")
                ?: FinanceWidgetSnapshot(status = "unavailable", month = month, year = year, categoryData = last?.categoryData))
        }
        if (request != generation) return
        val categoryRequest = categories ?: return
        if (categoryAccess != WidgetCategoryAccess.Allowed) {
            publish(requireNotNull(last).copy(categoryData = FinanceWidgetCategories(status = categoryAccess.status)))
            return
        }
        try {
            val response = categoryRequest(token, month, year)
            currentCoroutineContext().ensureActive()
            if (request != generation) return
            require(response.all { it.total_amount.isFinite() })
            require(response.map { it.category_id }.distinct().size == response.size)
            val top = response.sortedWith(compareByDescending<CategoryReportResponse> { it.total_amount }.thenBy { it.category_id })
                .take(3).map { FinanceWidgetCategoryValue(it.category_id, it.category_name.ifBlank { "Sem categoria" }, money(it.total_amount).removeSuffix(",00"), it.total_amount < 0) }
            publish(requireNotNull(last).copy(categoryData = FinanceWidgetCategories(status = "ready", updatedAt = now(), items = top)))
        } catch (cancel: CancellationException) { throw cancel }
        catch (expired: SessionExpiredException) {
            currentCoroutineContext().ensureActive()
            if (request != generation) return
            clear()
            throw expired
        } catch (error: Exception) {
            currentCoroutineContext().ensureActive()
            if (request != generation) return
            val current = requireNotNull(last)
            val denied = error is ApiResponseException && error.statusCode in listOf(401, 403)
            val categoryData = if (denied) FinanceWidgetCategories(status = if (error.errorCode == "premium_required") "premium_required" else "unavailable")
                else current.categoryData?.takeIf { it.status in listOf("ready", "stale") }?.copy(status = "stale") ?: FinanceWidgetCategories()
            publish(current.copy(categoryData = categoryData))
        }
    }
}
