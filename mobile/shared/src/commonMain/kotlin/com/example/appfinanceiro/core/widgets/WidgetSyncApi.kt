package com.example.appfinanceiro.core.widgets

import com.example.appfinanceiro.core.network.ApiTransport
import com.example.appfinanceiro.core.network.FinanceJson
import com.example.appfinanceiro.core.network.DefaultResponse
import kotlinx.serialization.Serializable
import kotlinx.serialization.SerialName
import kotlinx.serialization.encodeToString

@Serializable
data class WidgetRegistration(
    @SerialName("installation_id") val installationId: String,
    val platform: String,
    @SerialName("push_token") val pushToken: String = "",
    @SerialName("push_environment") val pushEnvironment: String = "production"
)

@Serializable
data class WidgetGrant(
    @SerialName("widget_token") val token: String,
    @SerialName("expires_at") val expiresAt: String,
    @SerialName("refresh_after_seconds") val refreshAfterSeconds: Int = 1800
)

class WidgetSyncApi(private val transport: ApiTransport) {
    suspend fun register(session: String, request: WidgetRegistration): WidgetGrant = transport.request(
        method = "PUT", path = "api/widgets/device", authorization = "Bearer $session",
        body = FinanceJson.encodeToString(request), authenticated = false)

    suspend fun snapshot(token: String, month: Int, year: Int): FinanceWidgetSnapshot = transport.request(
        method = "GET", path = "api/widgets/data/snapshot", authorization = "Widget $token",
        query = mapOf("month" to month, "year" to year), authenticated = false)

    suspend fun revoke(token: String): DefaultResponse = transport.request(
        method = "DELETE", path = "api/widgets/data/device", authorization = "Widget $token", authenticated = false)

    suspend fun updatePush(token: String, pushToken: String): DefaultResponse = transport.request(
        method = "PUT", path = "api/widgets/data/push", authorization = "Widget $token",
        body = FinanceJson.encodeToString(WidgetRegistration("", "", pushToken)), authenticated = false)
}
