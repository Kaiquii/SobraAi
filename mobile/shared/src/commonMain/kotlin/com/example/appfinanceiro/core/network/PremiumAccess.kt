package com.example.appfinanceiro.core.network

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
data class PremiumAccess(
    @SerialName("has_access") val hasAccess: Boolean,
    val source: String
)
