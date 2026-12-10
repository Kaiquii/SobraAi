package com.example.appfinanceiro.core.network

import io.ktor.http.URLProtocol
import io.ktor.http.Url
import io.ktor.http.encodedPath
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.encodeToString

@Serializable
data class PremiumPlan(
    val id: String,
    @SerialName("amount_cents") val amountCents: Long,
    val months: Int,
    val currency: String
)

@Serializable
data class PremiumBillingOverview(
    val access: PremiumAccess,
    val available: Boolean,
    val plans: List<PremiumPlan>,
    val checkout: PremiumCheckout? = null
)

@Serializable
data class PremiumCheckout(
    val plan: String,
    val status: String,
    @SerialName("checkout_url") val checkoutUrl: String? = null
) {
    fun hostedUrlFor(selectedPlan: String): String? {
        val raw = checkoutUrl ?: return null
        if (status != "pending" || plan != selectedPlan || !raw.startsWith("https://") ||
            raw.any { it.isWhitespace() || it.isISOControl() || it == '\\' }
        ) return null
        val url = runCatching { Url(raw) }.getOrNull() ?: return null
        return url.toString().takeIf {
            url.protocol == URLProtocol.HTTPS && url.port == URLProtocol.HTTPS.defaultPort &&
                url.user == null && url.password == null &&
                url.host in setOf("www.mercadopago.com.br", "www.mercadopago.com", "www.mercadopago.com.ar") &&
                url.encodedPath in setOf("/subscriptions/checkout", "/subscriptions/checkout/")
        }
    }
}

class PremiumBillingApi(private val transport: ApiTransport) {
    suspend fun getOverview(token: String): PremiumBillingOverview =
        transport.request("GET", "api/premium/billing", authorization = "Bearer $token")

    suspend fun startCheckout(token: String, plan: String): PremiumCheckout =
        transport.request(
            "POST", "api/premium/checkout", authorization = "Bearer $token",
            body = FinanceJson.encodeToString(HostedCheckoutRequest(plan, origin = "profile", channel = "web"))
        )

    // The purchase runs in the provider's hosted web checkout, even when it starts in Android.
    @Serializable
    private data class HostedCheckoutRequest(
        val plan: String,
        val origin: String,
        val channel: String
    )
}
