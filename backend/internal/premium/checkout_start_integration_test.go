//go:build integration

package premium

import (
	"Sobra_Ai_Back-end/internal/migrations"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func checkoutTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	host := "unix:///var/run/docker.sock"
	if runtime.GOOS == "windows" {
		host = "npipe:////./pipe/dockerDesktopLinuxEngine"
	}
	docker := func(args ...string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		out, err := exec.CommandContext(ctx, "docker", append([]string{"--host", host}, args...)...).CombinedOutput()
		return strings.TrimSpace(string(out)), err
	}
	name := fmt.Sprintf("sobraai-checkout-%d", time.Now().UnixNano())
	if out, err := docker("run", "--detach", "--rm", "--name", name, "--label", "sobraai.harness=true", "--tmpfs", "/var/lib/postgresql/data", "-p", "127.0.0.1::5432", "-e", "POSTGRES_PASSWORD=harness-only", "-e", "POSTGRES_DB=harness", "postgres:15-alpine"); err != nil {
		t.Fatalf("local Docker required: %v: %s", err, out)
	}
	t.Cleanup(func() {
		if out, err := docker("rm", "-f", name); err != nil {
			t.Errorf("cleanup: %v: %s", err, out)
		}
	})
	address, err := docker("port", name, "5432/tcp")
	if err != nil || !strings.HasPrefix(address, "127.0.0.1:") {
		t.Fatalf("unexpected local address: %q, %v", address, err)
	}
	dsn := fmt.Sprintf("host=127.0.0.1 port=%s user=postgres password=harness-only dbname=harness sslmode=disable connect_timeout=2", strings.TrimPrefix(address, "127.0.0.1:"))
	var db *gorm.DB
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
		if err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	return db
}

type checkoutTransport func(*http.Request) (*http.Response, error)

func (f checkoutTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func checkoutUser(t *testing.T, db *gorm.DB) uint {
	t.Helper()
	var id uint
	if err := db.Raw("INSERT INTO users (email, role) VALUES (?, 'user') RETURNING id", t.Name()+"@example.test").Scan(&id).Error; err != nil {
		t.Fatal(err)
	}
	return id
}

func TestGooglePlayCheckoutReplacesOnlyUnusedMercadoPago(t *testing.T) {
	db := checkoutTestDB(t)
	t.Setenv("MERCADO_PAGO_ACCESS_TOKEN", "test-token")
	t.Setenv("MERCADO_PAGO_WEBHOOK_SECRET", "test-secret")
	t.Setenv("PREMIUM_WEB_ORIGIN", "https://example.test")
	oldClient := providerClient
	t.Cleanup(func() { providerClient = oldClient })

	for _, tc := range []struct {
		name, localStatus, providerStatus, failure             string
		invoices, localInvoice, recovered, absent, lateInvoice bool
		wantErr                                                error
		wantStatus                                             string
		wantCancel                                             int
	}{
		{name: "abandoned PWA checkout", localStatus: "pending", providerStatus: "pending", wantStatus: "canceled", wantCancel: 1},
		{name: "provider already canceled", localStatus: "pending", providerStatus: "cancelled", wantStatus: "canceled"},
		{name: "authorization before webhook", localStatus: "pending", providerStatus: "authorized", wantErr: errBillingConflict, wantStatus: "active"},
		{name: "paused subscription", localStatus: "paused", providerStatus: "paused", wantErr: errBillingConflict, wantStatus: "paused"},
		{name: "provider invoice before webhook", localStatus: "pending", providerStatus: "pending", invoices: true, wantErr: errBillingConflict, wantStatus: "pending"},
		{name: "local invoice", localStatus: "pending", providerStatus: "pending", localInvoice: true, wantErr: errBillingConflict, wantStatus: "pending"},
		{name: "invoice during cancellation", localStatus: "pending", providerStatus: "pending", lateInvoice: true, wantErr: errBillingConflict, wantStatus: "pending", wantCancel: 1},
		{name: "invoice search unavailable", localStatus: "pending", providerStatus: "pending", failure: "invoice", wantStatus: "pending"},
		{name: "incomplete invoice search", localStatus: "pending", providerStatus: "pending", failure: "incomplete", wantErr: errInvalidProviderData, wantStatus: "pending"},
		{name: "provider lookup unavailable", localStatus: "pending", providerStatus: "pending", failure: "lookup", wantStatus: "pending"},
		{name: "cancellation unavailable", localStatus: "pending", providerStatus: "pending", failure: "cancel", wantStatus: "pending", wantCancel: 1},
		{name: "cancellation lost response", localStatus: "pending", providerStatus: "pending", failure: "lost-cancel", wantStatus: "pending", wantCancel: 1},
		{name: "post cancellation lookup unavailable", localStatus: "pending", providerStatus: "pending", failure: "post", wantStatus: "pending", wantCancel: 1},
		{name: "provider identity mismatch", localStatus: "pending", providerStatus: "pending", failure: "identity", wantErr: errInvalidProviderData, wantStatus: "pending"},
		{name: "recovered lost creation", localStatus: "creating", providerStatus: "pending", recovered: true, wantStatus: "canceled", wantCancel: 1},
		{name: "creation never reached provider", localStatus: "creating", absent: true, wantStatus: "failed"},
		{name: "unresolved creation", localStatus: "creating", failure: "search", wantErr: errCheckoutCreating, wantStatus: "creating"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			user := checkoutUser(t, db)
			id, providerID := fmt.Sprintf("attempt-%d", user), fmt.Sprintf("provider-%d", user)
			var storedProvider *string
			if tc.localStatus != "creating" {
				storedProvider = &providerID
			}
			attempt := billingAttempt{ID: id, UserID: user, Plan: "monthly", AmountCents: 1490, Origin: "profile", Channel: "pwa", Status: tc.localStatus, ProviderID: storedProvider, CheckoutURL: "https://www.mercadopago.com.br/subscriptions/checkout?test=1", PayerEmail: "original@example.test"}
			if err := db.Create(&attempt).Error; err != nil {
				t.Fatal(err)
			}
			if err := db.Exec("UPDATE premium_checkout_attempts SET created_at=now()-interval '6 days' WHERE id=?", id).Error; err != nil {
				t.Fatal(err)
			}
			if tc.localInvoice {
				if err := db.Exec(`INSERT INTO premium_billing_invoices (id,checkout_id,payment_id,status,provider_updated_at,period_start,period_end) VALUES (?,?,?,'pending',now(),now(),now()+interval '1 month')`, user, id, user).Error; err != nil {
					t.Fatal(err)
				}
			}
			status, cancels, invoiceReads := tc.providerStatus, 0, 0
			providerClient = &http.Client{Transport: checkoutTransport(func(req *http.Request) (*http.Response, error) {
				if req.URL.Host != "api.mercadopago.com" || req.Header.Get("Authorization") != "Bearer test-token" {
					t.Fatalf("unexpected request: %s", req.URL)
				}
				var body any
				switch {
				case req.URL.Path == "/preapproval/search":
					if tc.failure == "search" {
						return nil, errors.New("search unavailable")
					}
					if req.URL.Query().Get("payer_email") != "original@example.test" {
						t.Fatal("must recover with the persisted payer")
					}
					results := []map[string]any{}
					if tc.recovered {
						results = append(results, map[string]any{"id": providerID, "external_reference": id})
					}
					body = map[string]any{"paging": map[string]int{"offset": 0, "limit": 20, "total": len(results)}, "results": results}
				case req.URL.Path == "/authorized_payments/search":
					invoiceReads++
					if req.URL.Query().Get("preapproval_id") != providerID {
						t.Fatal("wrong invoice lookup")
					}
					if tc.failure == "invoice" || (tc.failure == "post" && cancels > 0) {
						return nil, errors.New("invoice lookup unavailable")
					}
					count := 0
					results := []map[string]int{}
					if tc.invoices || (tc.lateInvoice && cancels > 0) {
						count = 1
						results = append(results, map[string]int{"id": 1})
					}
					body = map[string]any{"paging": map[string]int{"total": count}, "results": results}
					if tc.failure == "incomplete" {
						body = map[string]any{"results": results}
					}
				case req.URL.Path == "/preapproval/"+providerID:
					if req.Method == "PUT" {
						cancels++
						var update map[string]string
						if json.NewDecoder(req.Body).Decode(&update) != nil || update["status"] != "cancelled" {
							t.Fatal("unexpected mutation")
						}
						if tc.failure == "cancel" {
							return nil, errors.New("cancellation unavailable")
						}
						status = "cancelled"
						if tc.failure == "lost-cancel" && cancels == 1 {
							return nil, errors.New("lost cancellation response")
						}
					} else if tc.failure == "lookup" {
						return nil, errors.New("lookup unavailable")
					}
					reference := id
					if tc.failure == "identity" {
						reference = "another-attempt"
					}
					body = map[string]any{"id": providerID, "external_reference": reference, "status": status, "version": 2, "init_point": attempt.CheckoutURL, "auto_recurring": map[string]any{"frequency": 1, "frequency_type": "months", "transaction_amount": 14.90, "currency_id": "BRL"}}
				default:
					t.Fatalf("unexpected request: %s %s", req.Method, req.URL.Path)
				}
				data, _ := json.Marshal(body)
				return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(string(data)))}, nil
			})}
			key, err := googlePlayStart(db, user, "monthly", "current@example.test")
			wantFailure := tc.wantErr != nil || tc.failure != ""
			if (err != nil) != wantFailure || (tc.wantErr != nil && !errors.Is(err, tc.wantErr)) {
				t.Fatalf("key=%q err=%v expected=%v", key, err, tc.wantErr)
			}
			if err != nil && key != "" {
				t.Fatal("failed checkout exposed a purchase identity")
			}
			var saved billingAttempt
			if err := db.Take(&saved, "id=?", id).Error; err != nil {
				t.Fatal(err)
			}
			if saved.Status != tc.wantStatus || cancels != tc.wantCancel {
				t.Fatalf("status=%s cancels=%d", saved.Status, cancels)
			}
			var count int64
			if err := db.Table("premium_google_play_purchases").Where("user_id=?", user).Count(&count).Error; err != nil {
				t.Fatal(err)
			}
			if (count == 1) != !wantFailure {
				t.Fatalf("unexpected Google Play reservations: %d", count)
			}
			if !wantFailure && !tc.absent && invoiceReads < 2 {
				t.Fatal("must recheck invoices after closing the old link")
			}
			if tc.failure == "lost-cancel" {
				key, err = googlePlayStart(db, user, "monthly", "")
				if err != nil || key == "" || cancels != 1 {
					t.Fatalf("retry must recover confirmed cancellation: %s %v cancels=%d", key, err, cancels)
				}
			}
		})
	}
}

func TestGooglePlayCheckoutReservationRetries(t *testing.T) {
	db := checkoutTestDB(t)
	user := checkoutUser(t, db)
	const callers = 8
	keys := make(chan string, callers)
	errs := make(chan error, callers)
	var group sync.WaitGroup
	for range callers {
		group.Go(func() { key, err := googlePlayStart(db, user, "monthly", ""); keys <- key; errs <- err })
	}
	group.Wait()
	close(keys)
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	var first string
	for key := range keys {
		if first == "" {
			first = key
		}
		if key != first {
			t.Fatal("concurrent retries created different identities")
		}
	}
	var before, after time.Time
	if err := db.Raw("SELECT reserved_until FROM premium_google_play_purchases WHERE account_reference=?", first).Scan(&before).Error; err != nil {
		t.Fatal(err)
	}
	if key, err := googlePlayStart(db, user, "yearly", ""); !errors.Is(err, errBillingConflict) || key != "" {
		t.Fatalf("must not replace another plan: %q %v", key, err)
	}
	if _, err := googlePlayStart(db, user, "monthly", ""); err != nil {
		t.Fatal(err)
	}
	if err := db.Raw("SELECT reserved_until FROM premium_google_play_purchases WHERE account_reference=?", first).Scan(&after).Error; err != nil {
		t.Fatal(err)
	}
	if !before.Equal(after) {
		t.Fatal("retry extended reservation deadline")
	}
	if err := db.Exec("UPDATE premium_google_play_purchases SET status='pending',purchase_token='synthetic-token' WHERE account_reference=?", first).Error; err != nil {
		t.Fatal(err)
	}
	if key, err := googlePlayStart(db, user, "monthly", ""); !errors.Is(err, errBillingConflict) || key != "" {
		t.Fatalf("must preserve real pending purchase: %q %v", key, err)
	}
	mp, _ := billingConfig()
	if _, err := mp.startCheckout(db, user, "synthetic@example.test", checkoutRequest{Plan: "monthly", checkoutOrigin: checkoutOrigin{Origin: "profile", Channel: "web"}}); !errors.Is(err, errBillingConflict) {
		t.Fatalf("Web must respect Google Play pending purchase: %v", err)
	}
	var count int64
	if err := db.Table("premium_google_play_purchases").Where("user_id=?", user).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("reservations=%d err=%v", count, err)
	}
}
