package com.example.appfinanceiro.core.widgets

import com.example.appfinanceiro.core.data.SessionExpiredException
import com.example.appfinanceiro.core.network.SummaryResponse
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.async
import kotlinx.coroutines.withContext
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertTrue
import kotlin.test.assertFailsWith

@OptIn(kotlinx.coroutines.ExperimentalCoroutinesApi::class)
class FinanceWidgetsTest {
    private class Store : FinanceWidgetStore {
        var snapshot = FinanceWidgetSnapshot()
        override fun write(snapshot: FinanceWidgetSnapshot) { this.snapshot = snapshot }
    }

    private fun summary(month: Int = 12, year: Int = 2026) = SummaryResponse(
        month, year, 1000.0, 300.0, 50.0, -25.0, 210.0, 40.0, 1025.0, 90.0, 10.0,
        1125.0, 999.0, 1400.0, va = 200.0, vr = 100.0, restante_va = 175.0, restante_vr = -5.0,
        exclude_va_from_available = true, exclude_vr_from_available = true)

    @Test fun usesAuthoritativeAvailableAndAllFiveRemainingValues() = runTest {
        val store = Store()
        val calls = mutableListOf<Triple<String, Int, Int>>()
        val controller = FinanceWidgetController(store, { token, month, year ->
            calls += Triple(token, month, year); summary()
        }, { "money:$it" }, { 1234 })
        controller.refresh("private-token", 12, 2026)
        assertEquals(listOf(Triple("private-token", 12, 2026)), calls)
        assertEquals("money:999.0", store.snapshot.available)
        assertEquals(listOf("money:-25.0", "money:210.0", "money:40.0", "money:175.0", "money:-5.0"), store.snapshot.sources.map { it.remaining })
        assertEquals(listOf("salary", "advance", "extra", "va", "vr"), store.snapshot.sources.map { it.id })
        assertTrue(store.snapshot.sources.first().negative)
        assertEquals("Disponível sem VA e VR", store.snapshot.excludedBenefits)
        assertEquals(1234L, store.snapshot.updatedAt)
        assertFalse(store.snapshot.encode().contains("private-token"))
    }

    @Test fun hiddenAndLogoutRemoveAllFinancialValues() = runTest {
        val store = Store()
        val controller = FinanceWidgetController(store, { _, _, _ -> summary() }, Double::toString)
        controller.refresh("a", 12, 2026)
        controller.hide(12, 2026)
        assertEquals("hidden", store.snapshot.status)
        assertTrue(store.snapshot.sources.isEmpty())
        assertEquals("", store.snapshot.available)
        controller.clear()
        assertEquals(FinanceWidgetSnapshot(), store.snapshot)
    }

    @Test fun failedRefreshKeepsSamePeriodWithOriginalTimestampAndStaleStatus() = runTest {
        val store = Store()
        var fail = false
        val controller = FinanceWidgetController(store, { _, _, _ -> if (fail) error("offline") else summary() }, Double::toString, { 777 })
        controller.refresh("a", 12, 2026)
        val first = store.snapshot
        fail = true
        controller.refresh("a", 12, 2026)
        assertEquals(first.copy(status = "stale"), store.snapshot)
    }

    @Test fun failureOnDifferentPeriodCannotRelabelPreviousMonth() = runTest {
        val store = Store()
        val controller = FinanceWidgetController(store, { _, month, year ->
            if (month == 1) error("offline") else summary(month, year)
        }, Double::toString)
        controller.refresh("a", 12, 2026)
        controller.refresh("a", 1, 2027)
        assertEquals("unavailable", store.snapshot.status)
        assertEquals(2027, store.snapshot.year)
        assertTrue(store.snapshot.sources.isEmpty())
    }

    @Test fun wrongPeriodAndInvalidNumbersAreUnavailable() = runTest {
        val store = Store()
        var wrongPeriod = true
        val controller = FinanceWidgetController(store, { _, _, _ ->
            if (wrongPeriod) summary(11) else summary().copy(restante_va = Double.NaN)
        }, Double::toString)
        controller.refresh("a", 12, 2026)
        assertEquals("unavailable", store.snapshot.status)
        wrongPeriod = false
        controller.refresh("a", 12, 2026)
        assertEquals("unavailable", store.snapshot.status)
        assertTrue(store.snapshot.sources.isEmpty())
    }

    @Test fun logoutOrPrivacyDuringRequestRejectsLateResponse() = runTest {
        for (hide in listOf(false, true)) {
            val store = Store()
            val response = CompletableDeferred<SummaryResponse>()
            val controller = FinanceWidgetController(store, { _, _, _ -> response.await() }, Double::toString)
            val request = async { controller.refresh("a", 12, 2026) }
            runCurrent()
            if (hide) controller.hide(12, 2026) else controller.clear()
            response.complete(summary())
            request.await()
            assertEquals(if (hide) "hidden" else "signed_out", store.snapshot.status)
            assertTrue(store.snapshot.sources.isEmpty())
        }
    }

    @Test fun accountSwitchCannotReuseOldValuesOnFailureOrLateResponse() = runTest {
        val store = Store()
        val late = CompletableDeferred<SummaryResponse>()
        val controller = FinanceWidgetController(store, { token, _, _ ->
            if (token == "old") late.await() else error("offline")
        }, Double::toString)
        val first = async { controller.refresh("old", 12, 2026) }
        runCurrent()
        controller.refresh("new", 12, 2026)
        late.complete(summary())
        first.await()
        assertEquals("unavailable", store.snapshot.status)
        assertTrue(store.snapshot.sources.isEmpty())
    }

    @Test fun expiredSessionClearsInsteadOfRetainingFinancialValues() = runTest {
        val store = Store()
        var expired = false
        val controller = FinanceWidgetController(store, { _, _, _ ->
            if (expired) throw SessionExpiredException() else summary()
        }, Double::toString)
        controller.refresh("a", 12, 2026)
        expired = true
        assertFailsWith<SessionExpiredException> { controller.refresh("a", 12, 2026) }
        assertEquals(FinanceWidgetSnapshot(), store.snapshot)
    }

    @Test fun canceledRequestDoesNotOverwriteExistingSnapshot() = runTest {
        val store = Store()
        val late = CompletableDeferred<SummaryResponse>()
        var wait = false
        val controller = FinanceWidgetController(store, { _, _, _ -> if (wait) late.await() else summary() }, Double::toString)
        controller.refresh("a", 12, 2026)
        val first = store.snapshot
        wait = true
        val request = async { controller.refresh("a", 12, 2026) }
        runCurrent()
        request.cancel()
        request.join()
        assertEquals(first, store.snapshot)
    }

    @Test fun obsoleteExpiryDoesNotInvalidateCurrentAccountOrPrivacy() = runTest {
        for (hide in listOf(false, true)) {
            val store = Store()
            val oldResponse = CompletableDeferred<SummaryResponse>()
            val controller = FinanceWidgetController(store, { token, _, _ ->
                if (token == "old") oldResponse.await() else summary()
            }, Double::toString)
            val old = async { controller.refresh("old", 12, 2026) }
            runCurrent()
            controller.refresh("current", 12, 2026)
            if (hide) controller.hide(12, 2026)
            val expected = store.snapshot
            oldResponse.completeExceptionally(SessionExpiredException())
            old.await()
            assertEquals(expected, store.snapshot)
        }
    }

    @Test fun canceledExpiryCannotRequestLogoutOrOverwriteSnapshot() = runTest {
        val store = Store()
        val release = CompletableDeferred<Unit>()
        val controller = FinanceWidgetController(store, { token, _, _ ->
            if (token == "old") withContext(NonCancellable) {
                release.await()
                throw SessionExpiredException()
            } else summary()
        }, Double::toString)
        var requestedLogout = false
        val old = async {
            try { controller.refresh("old", 12, 2026) }
            catch (_: SessionExpiredException) { requestedLogout = true }
        }
        runCurrent()
        old.cancel()
        controller.refresh("current", 12, 2026)
        val expected = store.snapshot
        release.complete(Unit)
        old.join()
        assertFalse(requestedLogout)
        assertEquals(expected, store.snapshot)
    }

    @Test fun snapshotCodecRejectsCorruptionAndUnknownVersions() {
        assertEquals(FinanceWidgetSnapshot(), FinanceWidgetSnapshot.decode("broken"))
        assertEquals(FinanceWidgetSnapshot(), FinanceWidgetSnapshot.decode("{\"version\":2}"))
        val hidden = FinanceWidgetSnapshot(status = "hidden", month = 1, year = 2027)
        assertEquals(hidden, FinanceWidgetSnapshot.decode(hidden.encode()))
        assertFalse(hidden.belongsTo(12, 2026))
    }
}
