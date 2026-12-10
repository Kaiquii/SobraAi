package com.example.appfinanceiro.platform

import android.app.Activity
import com.android.billingclient.api.BillingClient
import com.android.billingclient.api.BillingClientStateListener
import com.android.billingclient.api.BillingFlowParams
import com.android.billingclient.api.BillingResult
import com.android.billingclient.api.PendingPurchasesParams
import com.android.billingclient.api.ProductDetails
import com.android.billingclient.api.Purchase
import com.android.billingclient.api.QueryProductDetailsParams
import com.android.billingclient.api.QueryPurchasesParams
import com.example.appfinanceiro.core.network.PlayCheckoutResult
import com.example.appfinanceiro.core.network.PlayPremiumCheckout
import com.example.appfinanceiro.core.network.PremiumBillingApi
import com.example.appfinanceiro.core.network.PremiumPlan
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withTimeoutOrNull

internal class AndroidPlayPremiumCheckout(
    private val activity: Activity,
    private val api: PremiumBillingApi,
) : PlayPremiumCheckout {
    private val connection = Mutex()
    private var checkout: CompletableDeferred<Pair<Int, List<Purchase>>>? = null
    private val client = BillingClient.newBuilder(activity.applicationContext)
        .enablePendingPurchases(PendingPurchasesParams.newBuilder().enableOneTimeProducts().build())
        .enableAutoServiceReconnection()
        .setListener { result, purchases -> checkout?.complete(result.responseCode to purchases.orEmpty()) }
        .build()

    private suspend fun connect() = connection.withLock {
        if (client.isReady) return@withLock
        val setup = CompletableDeferred<BillingResult>()
        client.startConnection(object : BillingClientStateListener {
            override fun onBillingSetupFinished(result: BillingResult) { setup.complete(result) }
            override fun onBillingServiceDisconnected() {
                setup.completeExceptionally(IllegalStateException("Google Play desconectado"))
            }
        })
        check(withTimeoutOrNull(10_000) { setup.await() }?.responseCode == BillingClient.BillingResponseCode.OK)
    }

    private suspend fun details(productId: String): ProductDetails? {
        connect()
        val query = QueryProductDetailsParams.newBuilder().setProductList(listOf(
            QueryProductDetailsParams.Product.newBuilder().setProductId(productId)
                .setProductType(BillingClient.ProductType.SUBS).build()
        )).build()
        val answer = CompletableDeferred<List<ProductDetails>>()
        client.queryProductDetailsAsync(query) { result, products ->
            when (result.responseCode) {
                BillingClient.BillingResponseCode.OK -> answer.complete(products.productDetailsList)
                BillingClient.BillingResponseCode.ITEM_UNAVAILABLE -> answer.complete(emptyList())
                else -> answer.completeExceptionally(IllegalStateException("Catálogo do Google Play indisponível"))
            }
        }
        return checkNotNull(withTimeoutOrNull(10_000) { answer.await() }).singleOrNull { it.productId == productId }
    }

    override suspend fun plans(productId: String): List<PremiumPlan> = details(productId)
        ?.subscriptionOfferDetails.orEmpty().mapNotNull { offer ->
            val months = when (offer.basePlanId) { "monthly" -> 1; "yearly" -> 12; else -> return@mapNotNull null }
            val price = offer.pricingPhases.pricingPhaseList.singleOrNull() ?: return@mapNotNull null
            val period = if (months == 1) "P1M" else "P1Y"
            if (offer.offerId != null || price.billingPeriod != period ||
                price.recurrenceMode != ProductDetails.RecurrenceMode.INFINITE_RECURRING) return@mapNotNull null
            PremiumPlan(offer.basePlanId, price.priceAmountMicros / 10_000, months, price.priceCurrencyCode,
                formattedPrice = price.formattedPrice)
        }

    override suspend fun purchase(sessionToken: String, productId: String, planId: String): PlayCheckoutResult {
        check(checkout == null)
        val product = checkNotNull(details(productId))
        val offer = checkNotNull(product.subscriptionOfferDetails.orEmpty().singleOrNull {
            it.basePlanId == planId && it.offerId == null
        })
        val reference = api.reservePlayCheckout(sessionToken, planId)
        val callback = CompletableDeferred<Pair<Int, List<Purchase>>>()
        checkout = callback
        try {
            val item = BillingFlowParams.ProductDetailsParams.newBuilder().setProductDetails(product)
                .setOfferToken(offer.offerToken).build()
            val launched = client.launchBillingFlow(activity, BillingFlowParams.newBuilder()
                .setObfuscatedAccountId(reference.value).setProductDetailsParamsList(listOf(item)).build())
            if (launched.responseCode != BillingClient.BillingResponseCode.OK) {
                api.releasePlayCheckout(sessionToken, reference)
                if (launched.responseCode == BillingClient.BillingResponseCode.ITEM_ALREADY_OWNED &&
                    restore(sessionToken)) return PlayCheckoutResult.Confirmed
                error("Não foi possível abrir o Google Play")
            }
            val (code, purchases) = callback.await()
            if (code == BillingClient.BillingResponseCode.USER_CANCELED) {
                api.releasePlayCheckout(sessionToken, reference)
                return PlayCheckoutResult.Canceled
            }
            if (code == BillingClient.BillingResponseCode.ITEM_ALREADY_OWNED) {
                api.releasePlayCheckout(sessionToken, reference)
                if (restore(sessionToken)) return PlayCheckoutResult.Confirmed
            }
            check(code == BillingClient.BillingResponseCode.OK)
            val purchase = checkNotNull(purchases.singleOrNull {
                productId in it.products && it.accountIdentifiers?.obfuscatedAccountId == reference.value
            })
            val access = api.confirmPlayCheckout(sessionToken, purchase.purchaseToken)
            return if (access.hasAccess) PlayCheckoutResult.Confirmed else PlayCheckoutResult.Pending
        } finally {
            checkout = null
        }
    }

    suspend fun restore(sessionToken: String): Boolean {
        connect()
        val answer = CompletableDeferred<List<Purchase>>()
        client.queryPurchasesAsync(QueryPurchasesParams.newBuilder().setProductType(BillingClient.ProductType.SUBS).build()) { result, purchases ->
            if (result.responseCode == BillingClient.BillingResponseCode.OK) answer.complete(purchases)
            else answer.completeExceptionally(IllegalStateException("Não foi possível consultar compras no Google Play"))
        }
        var confirmed = false
        for (purchase in checkNotNull(withTimeoutOrNull(10_000) { answer.await() })) {
            if ("premium" !in purchase.products) continue
            try {
                if (api.confirmPlayCheckout(sessionToken, purchase.purchaseToken).hasAccess) confirmed = true
            } catch (failure: com.example.appfinanceiro.core.data.ApiResponseException) {
                if (failure.errorCode != "invalid_play_purchase") throw failure
            }
        }
        return confirmed
    }

    fun close() { client.endConnection() }
}
