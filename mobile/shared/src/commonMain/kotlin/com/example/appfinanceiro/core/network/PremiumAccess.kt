package com.example.appfinanceiro.core.network

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class PremiumAccess(
    @SerialName("has_access") val hasAccess: Boolean,
    val source: String,
    val subscription: PremiumSubscription? = null
)

@Serializable
data class PremiumSubscription(
    val plan: String,
    val provider: String,
    val status: String,
    @SerialName("paid_until") val paidUntil: String? = null
)
