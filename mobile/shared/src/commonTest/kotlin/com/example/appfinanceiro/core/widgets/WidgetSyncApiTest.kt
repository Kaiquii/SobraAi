package com.example.appfinanceiro.core.widgets

import com.example.appfinanceiro.core.data.ApiResponseException
import com.example.appfinanceiro.core.network.ApiConfiguration
import com.example.appfinanceiro.core.network.ApiTransport
import io.ktor.client.HttpClient
import io.ktor.client.engine.mock.*
import io.ktor.http.*
import kotlinx.coroutines.test.runTest
import kotlin.test.*

class WidgetSyncApiTest {
    @Test fun registrationUsesLoginButReadsUseOnlyWidgetCredential() = runTest {
        val requests = mutableListOf<String>()
        val client = HttpClient(MockEngine { request ->
            requests += request.headers[HttpHeaders.Authorization].orEmpty()
            if (request.url.encodedPath.endsWith("/device")) {
                respond("""{"widget_token":"synthetic-widget","expires_at":"2027-01-01T00:00:00Z","refresh_after_seconds":1800}""", headers = headersOf(HttpHeaders.ContentType, "application/json"))
            } else {
                assertEquals("12", request.url.parameters["month"])
                respond("""{"version":1,"status":"ready","month":12,"year":2026,"updatedAt":1234}""", headers = headersOf(HttpHeaders.ContentType, "application/json"))
            }
        })
        try {
            val api = WidgetSyncApi(ApiTransport(client, ApiConfiguration("https://example.invalid/")))
            val grant = api.register("synthetic-login", WidgetRegistration("synthetic-installation", "android"))
            assertEquals("synthetic-widget", grant.token)
            val snapshot = api.snapshot(grant.token, 12, 2026)
            assertTrue(snapshot.belongsTo(12, 2026))
            assertEquals(listOf("Bearer synthetic-login", "Widget synthetic-widget"), requests)
        } finally { client.close() }
    }
    @Test fun expiredWidgetDoesNotExpireTheMainAppSession() = runTest {
        val client = HttpClient(MockEngine { respond("""{"error":"revoked"}""", HttpStatusCode.Unauthorized, headersOf(HttpHeaders.ContentType, "application/json")) })
        try {
            val api = WidgetSyncApi(ApiTransport(client, ApiConfiguration("https://example.invalid/")))
            val error = assertFailsWith<ApiResponseException> { api.snapshot("revoked-widget", 12, 2026) }
            assertEquals(401, error.statusCode)
        } finally { client.close() }
    }
}
