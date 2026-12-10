//go:build integration

package main

import (
	"Sobra_Ai_Back-end/internal/auth"
	"Sobra_Ai_Back-end/internal/database"
	"Sobra_Ai_Back-end/internal/migrations"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func seedIntegrationCourtesy(t *testing.T, db *gorm.DB, userID uint) {
	t.Helper()
	if err := db.Exec("INSERT INTO premium_courtesies (user_id, source) VALUES (?, 'legacy')", userID).Error; err != nil {
		t.Fatal(err)
	}
}

func TestIntegrationPremiumAccess(t *testing.T) {
	db := disposablePostgres(t)
	exec := func(query string, args ...any) {
		t.Helper()
		if err := db.Exec(query, args...).Error; err != nil {
			t.Fatal(err)
		}
	}
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	// Recreate schema 10 before inserting accounts to exercise the real backfill.
	exec("DROP TABLE premium_courtesies, premium_subscriptions, premium_billing_invoices, premium_checkout_attempts, premium_google_play_purchases; DELETE FROM schema_migrations WHERE version >= 11")
	if err := migrations.Validate(db); !errors.Is(err, migrations.ErrPendingMigrations) {
		t.Fatalf("schema 10 must require an upgrade: %v", err)
	}
	const password = "premium-fixture-password"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	createUser := func(name, role string) auth.User {
		t.Helper()
		user := auth.User{Name: name, Email: name + "@example.test", Role: role, Password: string(hash)}
		if err := db.Create(&user).Error; err != nil {
			t.Fatal(err)
		}
		return user
	}
	free, legacy, paid, admin := createUser("free", "user"), createUser("legacy", "premium"), createUser("paid", "user"), createUser("admin", "admin")
	for range 2 {
		if err := migrations.Up(db); err != nil {
			t.Fatal(err)
		}
	}
	if err := migrations.Validate(db); err != nil {
		t.Fatal(err)
	}
	var legacyCount int64
	if err := db.Table("premium_courtesies").Where("user_id = ? AND source = 'legacy' AND granted_by IS NULL AND revoked_at IS NULL", legacy.ID).Count(&legacyCount).Error; err != nil || legacyCount != 1 {
		t.Fatalf("legacy role must migrate once with no invented actor: count=%d err=%v", legacyCount, err)
	}
	staleRole := createUser("stale-role", "premium")
	exec("INSERT INTO premium_subscriptions (user_id, plan, provider, status) VALUES (?, 'yearly', 'fixture', 'pending')", paid.ID)

	previous := database.DB
	database.DB = db
	t.Cleanup(func() { database.DB = previous })
	const secret = "premium-test-signing-key"
	t.Setenv("JWT_SECRET", secret)
	t.Setenv("UPLOADS_DIR", t.TempDir())
	gin.SetMode(gin.TestMode)
	router := newRouter()
	token := func(user auth.User, claimRole string) string {
		t.Helper()
		signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user_id": user.ID, "role": claimRole, "exp": time.Now().Add(time.Hour).Unix(),
		}).SignedString([]byte(secret))
		if err != nil {
			t.Fatal(err)
		}
		return signed
	}
	request := func(method, path, token, body string, want int) map[string]any {
		t.Helper()
		req := httptest.NewRequest(method, "/api"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		response := httptest.NewRecorder()
		router.ServeHTTP(response, req)
		if response.Code != want {
			t.Fatalf("%s %s: status=%d want=%d body=%s", method, path, response.Code, want, response.Body.String())
		}
		var decoded map[string]any
		if err := json.Unmarshal(response.Body.Bytes(), &decoded); err != nil {
			t.Fatal(err)
		}
		return decoded
	}
	assertAccess := func(access map[string]any, source string, courtesy bool) {
		t.Helper()
		if access["source"] != source || access["has_access"] != (source != "free") || access["courtesy_active"] != courtesy {
			t.Fatalf("unexpected access: %v", access)
		}
	}
	freeToken, paidToken, adminToken := token(free, "admin"), token(paid, "user"), token(admin, "user")
	legacyToken := token(legacy, "premium")
	request(http.MethodGet, "/premium/access", "", "", 401)
	assertAccess(request(http.MethodGet, "/premium/access", freeToken, "", 200), "free", false)
	assertAccess(request(http.MethodGet, "/premium/access", token(staleRole, "premium"), "", 200), "free", false)
	assertAccess(request(http.MethodGet, "/premium/access", legacyToken, "", 200), "courtesy", true)
	assertAccess(request(http.MethodGet, "/premium/access", adminToken, "", 200), "admin", false)
	assertAccess(request(http.MethodGet, "/premium/access", paidToken, "", 200), "free", false)
	login := request(http.MethodPost, "/auth/login", "", fmt.Sprintf(`{"email":%q,"password":%q}`, legacy.Email, password), 200)
	loginUser := login["user"].(map[string]any)
	if loginUser["role"] != "premium" {
		t.Fatalf("legacy role changed at login: %v", loginUser)
	}
	assertAccess(loginUser["premium_access"].(map[string]any), "courtesy", true)

	summary := "/reports/summary?month=9&year=2026"
	request(http.MethodPost, "/incomes/", freeToken, `{"source":"Salario","amount":1234,"month":9,"year":2026}`, 201)
	if result := request(http.MethodGet, summary, freeToken, "", 200); result["salario"] != float64(1234) {
		t.Fatalf("free Home must return real finance data: %v", result)
	}
	request(http.MethodGet, "/expenses/", freeToken, "", 200)
	request(http.MethodGet, "/users/profile", freeToken, "", 200)
	for _, route := range []struct{ method, path string }{
		{"GET", "/reports/categories"}, {"GET", "/reports/chart"}, {"GET", "/reports/yearly-summary"},
		{"GET", "/reports/installment-commitments"}, {"GET", "/reports/month-comparison"}, {"GET", "/reports/export"},
		{"GET", "/patrimony/"}, {"PUT", "/patrimony/fgts"}, {"DELETE", "/patrimony/fgts"},
		{"POST", "/patrimony/investments"}, {"PATCH", "/patrimony/investments/1"}, {"DELETE", "/patrimony/investments/1"},
		{"GET", "/patrimony/investment-categories"}, {"POST", "/patrimony/investment-categories"},
		{"PATCH", "/patrimony/investment-categories/1"}, {"DELETE", "/patrimony/investment-categories/1"},
		{"POST", "/assistant/chat"}, {"GET", "/assistant/conversations"}, {"GET", "/assistant/conversations/1/messages"},
		{"DELETE", "/assistant/conversations/1"}, {"GET", "/assistant/models"},
		{"GET", "/assistant/model-preference"}, {"PUT", "/assistant/model-preference"},
	} {
		if response := request(route.method, route.path, freeToken, "", 403); response["code"] != "premium_required" {
			t.Fatalf("%s %s must require Premium: %v", route.method, route.path, response)
		}
	}
	request(http.MethodGet, "/patrimony/", adminToken, "", 200)
	request(http.MethodGet, "/assistant/conversations", legacyToken, "", 200)
	request(http.MethodGet, "/admin/users", legacyToken, "", 403)

	paidAdminPath := fmt.Sprintf("/admin/users/%d", paid.ID)
	request(http.MethodPatch, paidAdminPath+"/promote-premium", freeToken, "", 403)
	request(http.MethodPatch, fmt.Sprintf("/admin/users/%d/revoke-premium", admin.ID), adminToken, "", 403)
	exec(`UPDATE premium_subscriptions SET status = 'canceled', paid_from = now() - interval '1 day', paid_until = now() + interval '1 day' WHERE user_id = ?`, paid.ID)
	assertAccess(request(http.MethodGet, "/premium/access", paidToken, "", 200), "subscription", false)
	request(http.MethodPut, "/patrimony/fgts", paidToken, `{"amount":123.45}`, 200)
	for range 2 {
		request(http.MethodPatch, paidAdminPath+"/promote-premium", adminToken, "", 200)
	}
	combined := request(http.MethodGet, paidAdminPath+"/premium-access", adminToken, "", 200)
	assertAccess(combined, "courtesy", true)
	if sub := combined["subscription"].(map[string]any); sub["plan"] != "yearly" || sub["status"] != "canceled" || sub["provider"] != "fixture" || sub["paid_until"] == nil {
		t.Fatalf("subscription must remain visible with a courtesy: %v", sub)
	}
	for range 2 {
		request(http.MethodPatch, paidAdminPath+"/revoke-premium", adminToken, "", 200)
	}
	assertAccess(request(http.MethodGet, "/premium/access", paidToken, "", 200), "subscription", false)
	var audits []struct {
		GrantedBy, RevokedBy uint
		GrantedAt, RevokedAt time.Time
	}
	if err := db.Table("premium_courtesies").Where("user_id = ? AND source = 'admin'", paid.ID).Find(&audits).Error; err != nil ||
		len(audits) != 1 || audits[0].GrantedBy != admin.ID || audits[0].RevokedBy != admin.ID || audits[0].GrantedAt.IsZero() || audits[0].RevokedAt.Before(audits[0].GrantedAt) {
		t.Fatalf("expected one audited grant and revocation: %+v, %v", audits, err)
	}
	exec(`UPDATE premium_subscriptions SET status = 'expired', paid_from = now() - interval '2 days', paid_until = now() - interval '1 day' WHERE user_id = ?`, paid.ID)
	assertAccess(request(http.MethodGet, "/premium/access", paidToken, "", 200), "free", false)
	request(http.MethodGet, "/patrimony/", paidToken, "", 403)
	request(http.MethodGet, summary, paidToken, "", 200)
	request(http.MethodPatch, paidAdminPath+"/promote-premium", adminToken, "", 200)
	assertAccess(request(http.MethodGet, "/premium/access", paidToken, "", 200), "courtesy", true)
	if restored := request(http.MethodGet, "/patrimony/", paidToken, "", 200); restored["total_patrimony"] != float64(123.45) {
		t.Fatalf("access changes must preserve user data: %v", restored)
	}
}
