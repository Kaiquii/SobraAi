//go:build integration

package main

import (
	"Sobra_Ai_Back-end/internal/auth"
	"Sobra_Ai_Back-end/internal/database"
	"Sobra_Ai_Back-end/internal/migrations"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type billingTestTransport func(*http.Request) (*http.Response, error)

func (f billingTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestIntegrationPremiumCheckout(t *testing.T) {
	db := disposablePostgres(t)
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("DROP TABLE premium_billing_invoices, premium_checkout_attempts; DELETE FROM schema_migrations WHERE version IN (12, 13)").Error; err != nil {
		t.Fatal(err)
	}
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	oldDB, oldTransport := database.DB, http.DefaultTransport
	database.DB = db
	t.Cleanup(func() { database.DB, http.DefaultTransport = oldDB, oldTransport })
	t.Setenv("JWT_SECRET", "billing-test-jwt-key")
	t.Setenv("MERCADO_PAGO_ACCESS_TOKEN", "billing-test-provider-token")
	t.Setenv("MERCADO_PAGO_WEBHOOK_SECRET", "billing-test-webhook-key")
	t.Setenv("PREMIUM_WEB_ORIGIN", "https://sobra.example.test")
	t.Setenv("PREMIUM_CHECKOUT_ENABLED", "true")
	t.Setenv("UPLOADS_DIR", t.TempDir())
	gin.SetMode(gin.TestMode)
	createAccount := func(email string) string {
		t.Helper()
		user := auth.User{Name: "Teste", Email: email, Password: "unused", Role: "user"}
		if err := db.Create(&user).Error; err != nil {
			t.Fatal(err)
		}
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": user.ID, "exp": time.Now().Add(time.Hour).Unix(),
		}).SignedString([]byte("billing-test-jwt-key"))
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	monthly, yearly := createAccount("mensal@example.test"), createAccount("anual@example.test")
	providerSubscriptions := map[string]map[string]any{}
	invoices := map[string]map[string]any{}
	payments := map[string]map[string]any{}
	var checkoutCount int
	providerInvoiceCounts := map[string]int{}
	timeoutCreation := false
	storeBeforeTimeout := false
	searchUnavailable := false
	searches := 0
	const missingEmail = "ausente@example.test"
	const recoveredEmail = "recuperavel@example.test"
	fx := time.Now().UTC().Truncate(time.Second)
	http.DefaultTransport = billingTestTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Host != "api.mercadopago.com" || req.Header.Get("Authorization") != "Bearer billing-test-provider-token" {
			t.Fatalf("unexpected provider request: %s %s", req.Method, req.URL.Path)
		}
		path := req.URL.Path
		var record map[string]any
		switch {
		case req.Method == http.MethodPost && path == "/preapproval":
			checkoutCount++
			if timeoutCreation && !storeBeforeTimeout {
				return nil, fmt.Errorf("simulated connection loss")
			}
			if err := json.NewDecoder(req.Body).Decode(&record); err != nil {
				t.Fatal(err)
			}
			reference := record["external_reference"].(string)
			recurrence := record["auto_recurring"].(map[string]any)
			months, amount, email := float64(1), 14.90, "mensal@example.test"
			if checkoutCount == 2 {
				months, amount, email = 12, 149.90, "anual@example.test"
			} else if checkoutCount == 4 {
				email = missingEmail
			} else if checkoutCount == 5 {
				email = recoveredEmail
			} else if checkoutCount >= 6 {
				email = "novo@example.test"
				if checkoutCount == 8 {
					months, amount = 12, 149.90
				}
			}
			if record["status"] != "pending" || record["payer_email"] != email || recurrence["currency_id"] != "BRL" ||
				recurrence["frequency"] != months || recurrence["transaction_amount"] != amount ||
				record["back_url"] != "https://sobra.example.test/premium/retorno?compra="+reference {
				t.Fatalf("incorrect Mercado Pago request: %v", record)
			}
			id := fmt.Sprint(checkoutCount)
			record["id"] = id
			record["version"] = 1
			record["init_point"] = "https://www.mercadopago.com.br/subscriptions/checkout?preapproval_id=" + id
			providerSubscriptions[id] = record
			if timeoutCreation {
				return nil, fmt.Errorf("simulated lost creation response")
			}
		case path == "/preapproval/search":
			searches++
			if searchUnavailable {
				return nil, fmt.Errorf("simulated unavailable search")
			}
			lookup := req.URL.Query()
			offset, total := 0, 0
			results := []map[string]any{}
			switch lookup.Get("payer_email") {
			case missingEmail:
			case recoveredEmail:
				total = 2
				switch lookup.Get("offset") {
				case "0":
					results = append(results, map[string]any{"id": "other", "external_reference": 1234})
				case "1":
					offset = 1
					results = append(results, providerSubscriptions["5"])
				default:
					t.Fatalf("unexpected search offset %q", lookup.Get("offset"))
				}
			default:
				t.Fatalf("search did not use the original checkout email")
			}
			record = map[string]any{"paging": map[string]int{"offset": offset, "limit": 20, "total": total}, "results": results}
		case strings.HasPrefix(path, "/preapproval/"):
			record = providerSubscriptions[strings.TrimPrefix(path, "/preapproval/")]
			if req.Method == http.MethodPut {
				var cancel map[string]string
				if err := json.NewDecoder(req.Body).Decode(&cancel); err != nil || cancel["status"] != "cancelled" {
					t.Fatalf("incorrect cancellation: %v %v", cancel, err)
				}
				record["status"], record["version"] = "cancelled", 5
			}
		case path == "/authorized_payments/search":
			providerID := req.URL.Query().Get("preapproval_id")
			if providerSubscriptions[providerID] == nil || req.URL.Query().Get("limit") != "1" {
				t.Fatalf("invoice check must target the checkout being replaced")
			}
			count := providerInvoiceCounts[providerID]
			results := []map[string]any{}
			if count > 0 {
				results = append(results, map[string]any{"id": 44})
			}
			record = map[string]any{"paging": map[string]int{"total": count}, "results": results}
		case strings.HasPrefix(path, "/authorized_payments/"):
			record = invoices[strings.TrimPrefix(path, "/authorized_payments/")]
		case strings.HasPrefix(path, "/v1/payments/"):
			record = payments[strings.TrimPrefix(path, "/v1/payments/")]
		}
		if record == nil {
			t.Fatalf("unexpected provider resource: %s %s", req.Method, path)
		}
		data, err := json.Marshal(record)
		if err != nil {
			t.Fatal(err)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(string(data))), Header: make(http.Header)}, nil
	})
	router := newRouter()
	request := func(method, path, body, token string, expect int, headers map[string]string) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, "/api/premium"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		for key, value := range headers {
			req.Header.Set(key, value)
		}
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		if response.Code != expect {
			t.Fatalf("%s %s: HTTP %d, expected %d: %s", method, path, response.Code, expect, response.Body.String())
		}
		var decoded map[string]any
		if response.Body.Len() > 0 {
			if err := json.Unmarshal(response.Body.Bytes(), &decoded); err != nil {
				t.Fatal(err)
			}
		}
		return decoded
	}
	notify := func(topic, id string) {
		t.Helper()
		mac := hmac.New(sha256.New, []byte("billing-test-webhook-key"))
		mac.Write([]byte("id:" + id + ";request-id:test-request;ts:1704908010;"))
		request("POST", "/webhooks/mercado-pago?data.id="+id, fmt.Sprintf(`{"type":%q}`, topic), "", 200,
			map[string]string{"x-request-id": "test-request", "x-signature": "ts=1704908010,v1=" + hex.EncodeToString(mac.Sum(nil))})
	}
	addInvoice := func(id, paymentID int, subscription string, amount float64, start time.Time, status string) {
		invoices[fmt.Sprint(id)] = map[string]any{"id": id, "preapproval_id": subscription, "debit_date": start,
			"last_modified": fx, "transaction_amount": amount, "currency_id": "BRL", "payment": map[string]any{"id": paymentID}}
		payments[fmt.Sprint(paymentID)] = map[string]any{"id": paymentID, "status": status, "date_approved": fx,
			"date_last_updated": fx, "currency_id": "BRL", "transaction_amount": amount, "transaction_amount_refunded": 0}
	}
	monthlyBody := `{"plan":"monthly","origin":"patrimony","channel":"pwa","amount_cents":1}`
	request("POST", "/checkout", `{"plan":"monthly","origin":"https://other.example","channel":"web"}`, monthly, 400, nil)
	m := request("POST", "/checkout", monthlyBody, monthly, 200, nil)
	assertM := func(state string, hasAccess bool) map[string]any {
		t.Helper()
		result := request("GET", "/checkout/"+m["id"].(string)+"?status=approved", "", monthly, 200, nil)
		access := result["access"].(map[string]any)
		if result["state"] != state || access["has_access"] != hasAccess || result["checkout"].(map[string]any)["origin"] != "patrimony" {
			t.Fatalf("unexpected monthly status: %v", result)
		}
		return access
	}
	if again := request("POST", "/checkout", monthlyBody, monthly, 200, nil); again["id"] != m["id"] || checkoutCount != 1 {
		t.Fatal("pending checkout was duplicated")
	}
	y := request("POST", "/checkout", `{"plan":"yearly","origin":"reports","channel":"web"}`, yearly, 200, nil)
	monthlyPath := "/checkout/" + m["id"].(string)
	assistantOrigin := `{"origin":"expenses","open_assistant":true,"channel":"pwa"}`
	request("POST", monthlyPath+"/resume", assistantOrigin, yearly, 404, nil)
	request("POST", monthlyPath+"/resume", `{"origin":"//other.example","channel":"pwa"}`, monthly, 400, nil)
	request("POST", monthlyPath+"/resume", assistantOrigin, monthly, 200, nil)
	resumed := request("GET", monthlyPath, "", monthly, 200, nil)["checkout"].(map[string]any)
	if resumed["id"] != m["id"] || resumed["checkout_url"] != m["checkout_url"] || checkoutCount != 2 ||
		resumed["origin"] != "expenses" || resumed["open_assistant"] != true || resumed["channel"] != "pwa" {
		t.Fatalf("resume must keep the same subscription and record the new destination: %v", resumed)
	}
	request("POST", monthlyPath+"/resume", `{"origin":"patrimony","channel":"pwa"}`, monthly, 200, nil)
	request("GET", "/checkout/"+y["id"].(string), "", monthly, 404, nil)
	request("POST", "/webhooks/mercado-pago?data.id=1", `{"type":"subscription_preapproval"}`, "", 401, nil)
	providerSubscriptions["1"]["status"], providerSubscriptions["1"]["version"] = "authorized", 2
	notify("subscription_preapproval", "1")
	assertM("pending", false)
	start := fx.AddDate(0, 0, -3)
	addInvoice(10, 20, "1", 14.90, start, "approved")
	notify("subscription_authorized_payment", "10")
	first := assertM("confirmed", true)["subscription"].(map[string]any)
	t.Setenv("PREMIUM_CHECKOUT_ENABLED", "false")
	if billing := request("GET", "/billing", "", monthly, 200, nil); billing["available"] != false ||
		billing["access"].(map[string]any)["has_access"] != true {
		t.Fatalf("pausing checkout must hide availability and preserve paid access: %v", billing)
	}
	request("POST", "/checkout", monthlyBody, monthly, 503, nil)
	notify("subscription_authorized_payment", "10")
	if duplicate := assertM("confirmed", true)["subscription"].(map[string]any); duplicate["paid_until"] != first["paid_until"] {
		t.Fatal("duplicate notification extended access")
	}
	addInvoice(11, 21, "1", 14.90, start.AddDate(0, 1, 0), "rejected")
	notify("subscription_authorized_payment", "11")
	if declined := assertM("confirmed", true)["subscription"].(map[string]any); declined["paid_until"] != first["paid_until"] {
		t.Fatalf("declined renewal changed the current paid period: %v", declined)
	}
	payments["21"]["status"], payments["21"]["date_last_updated"] = "approved", fx.Add(time.Second)
	notify("subscription_authorized_payment", "11")
	notify("subscription_authorized_payment", "10")
	renewed := assertM("confirmed", true)["subscription"].(map[string]any)
	if renewed["paid_until"] == first["paid_until"] {
		t.Fatal("renewal did not extend the paid period")
	}
	request("POST", "/checkout/"+m["id"].(string)+"/cancel", "", monthly, 200, nil)
	if canceled := assertM("confirmed", true)["subscription"].(map[string]any); canceled["status"] != "canceled" || canceled["paid_until"] != renewed["paid_until"] {
		t.Fatalf("paid period changed on cancellation: %v", canceled)
	}
	payments["20"]["status"], payments["20"]["date_last_updated"] = "refunded", fx.Add(time.Second)
	notify("payment", "20")
	assertM("canceled", false) // The future renewal cannot fill the refunded earlier interval.
	payments["20"]["status"], payments["20"]["date_last_updated"] = "approved", fx
	notify("subscription_authorized_payment", "10")
	assertM("canceled", false) // An older approval cannot overwrite the refund.
	t.Setenv("PREMIUM_CHECKOUT_ENABLED", "true")

	providerSubscriptions["2"]["status"], providerSubscriptions["2"]["version"] = "authorized", 2
	addInvoice(12, 22, "2", 149.90, start, "rejected")
	notify("subscription_authorized_payment", "12")
	if result := request("GET", "/checkout/"+y["id"].(string), "", yearly, 200, nil); result["state"] != "rejected" {
		t.Fatalf("rejected payment did not remain unpaid: %v", result)
	}
	addInvoice(12, 23, "2", 149.90, start, "approved")
	payments["23"]["date_last_updated"] = fx.Add(time.Second)
	notify("subscription_authorized_payment", "12")
	result := request("GET", "/checkout/"+y["id"].(string), "", yearly, 200, nil)
	if result["state"] != "confirmed" {
		t.Fatalf("annual payment not confirmed: %v", result)
	}
	paidUntil := result["access"].(map[string]any)["subscription"].(map[string]any)["paid_until"].(string)
	if parsed, err := time.Parse(time.RFC3339Nano, paidUntil); err != nil || parsed.Year() != start.Year()+1 {
		t.Fatalf("invalid annual expiry: %s (%v)", paidUntil, err)
	}
	payments["23"]["status"], payments["23"]["date_last_updated"] = "charged_back", fx.Add(2*time.Second)
	notify("payment", "23")
	if result := request("GET", "/checkout/"+y["id"].(string), "", yearly, 200, nil); result["state"] != "charged_back" || result["access"].(map[string]any)["has_access"] != false {
		t.Fatalf("chargeback did not remove the paid access: %v", result)
	}

	timeoutCreation = true
	unknown := createAccount(missingEmail)
	request("POST", "/checkout", monthlyBody, unknown, 409, nil)
	request("POST", "/checkout", monthlyBody, unknown, 409, nil)
	if checkoutCount != 3 {
		t.Fatal("an ambiguous provider request was repeated")
	}
	unpublished := request("GET", "/billing", "", unknown, 200, nil)["checkout"].(map[string]any)
	unpublishedID := unpublished["id"].(string)
	unpublishedPath := "/checkout/" + unpublishedID
	if unpublished["status"] != "creating" || unpublished["checkout_url"] != nil || searches != 0 {
		t.Fatalf("fresh reservation should wait without publishing a checkout link: %v", unpublished)
	}
	ageReservation := func(id string) {
		t.Helper()
		if err := db.Exec("UPDATE premium_checkout_attempts SET created_at = statement_timestamp() - interval '2 minutes' WHERE id = ?", id).Error; err != nil {
			t.Fatal(err)
		}
	}
	ageReservation(unpublishedID)
	searchUnavailable = true
	if result := request("GET", unpublishedPath, "", unknown, 200, nil); result["state"] != "pending" {
		t.Fatalf("a provider error must not release the reservation: %v", result)
	}
	request("POST", "/checkout", monthlyBody, unknown, 409, nil)
	searchUnavailable = false
	if result := request("GET", unpublishedPath, "", unknown, 200, nil); result["state"] != "failed" {
		t.Fatalf("a complete empty search should release only the unpublished reservation: %v", result)
	}
	timeoutCreation = false
	replacement := request("POST", "/checkout", monthlyBody, unknown, 200, nil)
	if replacement["id"] == unpublishedID || checkoutCount != 4 {
		t.Fatalf("explicit retry should create exactly one replacement: %v", replacement)
	}
	providerSubscriptions["late"] = map[string]any{
		"id": "late", "version": 1, "status": "pending", "external_reference": unpublishedID,
		"auto_recurring": providerSubscriptions["4"]["auto_recurring"],
		"init_point":     "https://www.mercadopago.com.br/subscriptions/checkout?preapproval_id=late",
	}
	notify("subscription_preapproval", "late")
	if result := request("GET", unpublishedPath, "", unknown, 200, nil); result["state"] != "failed" {
		t.Fatalf("a delayed provider event reopened the unpublished checkout: %v", result)
	}

	timeoutCreation, storeBeforeTimeout = true, true
	recoverable := createAccount(recoveredEmail)
	request("POST", "/checkout", monthlyBody, recoverable, 409, nil)
	recoverableID := providerSubscriptions["5"]["external_reference"].(string)
	ageReservation(recoverableID)
	if err := db.Exec("UPDATE users SET email = ? WHERE email = ?", "alterado@example.test", recoveredEmail).Error; err != nil {
		t.Fatal(err)
	}
	recovered := request("GET", "/billing", "", recoverable, 200, nil)["checkout"].(map[string]any)
	if recovered["id"] != recoverableID || recovered["status"] != "pending" || recovered["checkout_url"] != providerSubscriptions["5"]["init_point"] ||
		checkoutCount != 5 || searches != 4 {
		t.Fatalf("same checkout should be recovered from the original payer and later search page: %v", recovered)
	}

	// Simulate the persisted projection from before a gap. Both invoices are
	// already recorded and there is no new webhook at the second start.
	providerSubscriptions["5"]["status"], providerSubscriptions["5"]["version"] = "authorized", 2
	nextStart := time.Date(fx.Year(), fx.Month(), 1, 0, 0, 0, 0, time.UTC)
	firstEnd := nextStart.AddDate(0, 0, -7)
	firstStart := firstEnd.AddDate(0, -1, 0)
	nextEnd := nextStart.AddDate(0, 1, 0)
	addInvoice(13, 24, "5", 14.90, nextStart, "approved")
	notify("subscription_authorized_payment", "13")
	if err := db.Exec(`INSERT INTO premium_billing_invoices
		(id, checkout_id, payment_id, status, provider_updated_at, period_start, period_end)
		VALUES (14, ?, 25, 'approved', ?, ?, ?)`, recoverableID, fx, firstStart, firstEnd).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`UPDATE premium_subscriptions SET paid_from = ?, paid_until = ?
		WHERE user_id = (SELECT user_id FROM premium_checkout_attempts WHERE id = ?)`, firstStart, firstEnd, recoverableID).Error; err != nil {
		t.Fatal(err)
	}
	access := request("GET", "/access", "", recoverable, 200, nil)
	subscription := access["subscription"].(map[string]any)
	paidFrom, _ := time.Parse(time.RFC3339Nano, subscription["paid_from"].(string))
	recoveredPaidUntil, _ := time.Parse(time.RFC3339Nano, subscription["paid_until"].(string))
	if access["source"] != "subscription" || !paidFrom.Equal(nextStart) || !recoveredPaidUntil.Equal(nextEnd) {
		t.Fatalf("next approved interval should be served without updating the projection: %v", access)
	}
	if result := request("GET", "/checkout/"+recoverableID, "", recoverable, 200, nil); result["state"] != "confirmed" {
		t.Fatalf("the checkout return should also recognize the next interval: %v", result)
	}

	timeoutCreation, storeBeforeTimeout = false, false
	newBuyer := createAccount("novo@example.test")
	old := request("POST", "/checkout", monthlyBody, newBuyer, 200, nil)
	oldID := old["id"].(string)
	if err := db.Exec("UPDATE premium_checkout_attempts SET created_at = now() - interval '1 hour' WHERE id = ?", oldID).Error; err != nil {
		t.Fatal(err)
	}
	providerInvoiceCounts["6"] = 1
	request("POST", "/checkout", monthlyBody, newBuyer, 409, nil)
	if checkoutCount != 6 || providerSubscriptions["6"]["status"] != "pending" {
		t.Fatal("a provider invoice must protect the previous checkout, even before the webhook")
	}
	delete(providerInvoiceCounts, "6")
	fresh := request("POST", "/checkout", monthlyBody, newBuyer, 200, nil)
	if fresh["id"] == oldID || providerSubscriptions["6"]["status"] != "cancelled" {
		t.Fatal("an unused stale checkout must close before a replacement is created")
	}
	if previous := request("GET", "/checkout/"+oldID, "", newBuyer, 200, nil); previous["state"] != "canceled" {
		t.Fatalf("the previous return link lost its final state: %v", previous)
	}

	request("POST", "/checkout", strings.Replace(monthlyBody, "monthly", "yearly", 1), newBuyer, 200, nil)
	if checkoutCount != 8 || providerSubscriptions["7"]["status"] != "cancelled" {
		t.Fatal("choosing the other plan must close the unused earlier checkout")
	}
	providerSubscriptions["8"]["status"], providerSubscriptions["8"]["version"] = "authorized", 2
	request("POST", "/checkout", monthlyBody, newBuyer, 409, nil)
	open := request("GET", "/billing", "", newBuyer, 200, nil)["checkout"].(map[string]any)
	if checkoutCount != 8 || open["status"] != "active" || providerSubscriptions["8"]["status"] != "authorized" {
		t.Fatalf("a delayed authorization must block checkout replacement and refresh its local state: %v", open)
	}
}
