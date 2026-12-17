package com.example.appfinanceiro.core.network

fun supportsExpenseAdvance(type: String): Boolean = when (type.trim().lowercase()) {
    "única", "unica", "parcelada" -> true
    else -> false
}

val Expense.supportsAdvance: Boolean get() = supportsExpenseAdvance(type)
