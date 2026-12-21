package com.example.appfinanceiro.core.widgets

import com.example.appfinanceiro.core.data.SessionExpiredException
import com.example.appfinanceiro.core.network.SummaryResponse
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.ensureActive
import kotlinx.serialization.Serializable
import kotlinx.serialization.json.Json
import kotlin.time.Clock

interface FinanceWidgetStore {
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
    val sources: List<FinanceWidgetSourceValue> = emptyList()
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
    private val now: () -> Long = { Clock.System.now().toEpochMilliseconds() }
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

    suspend fun refresh(token: String, month: Int, year: Int) {
        if (token.isBlank()) { clear(); return }
        if (owner != token) { clear(); owner = token }
        val request = ++generation
        if (last?.belongsTo(month, year) == false) last = null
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
                income = money(data.total_income), expense = money(data.total_expense),
                excludedBenefits = if (excluded.isEmpty()) "" else "Disponível sem ${excluded.joinToString(" e ")}",
                sources = FinanceWidgetSource.entries.zip(amounts) { source, amount ->
                    FinanceWidgetSourceValue(source.id, source.label, money(amount), amount < 0)
                })
            store.write(next)
            last = next
        } catch (cancel: CancellationException) { throw cancel }
        catch (expired: SessionExpiredException) {
            currentCoroutineContext().ensureActive()
            if (request != generation) return
            clear()
            throw expired
        } catch (_: Exception) {
            currentCoroutineContext().ensureActive()
            if (request == generation) store.write(last?.copy(status = "stale")
                ?: FinanceWidgetSnapshot(status = "unavailable", month = month, year = year))
        }
    }
}
