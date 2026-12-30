//go:build widgetintegration

package widgets

import (
	"Sobra_Ai_Back-end/internal/auth"
	"Sobra_Ai_Back-end/internal/database"
	"Sobra_Ai_Back-end/internal/incomes"
	"Sobra_Ai_Back-end/internal/migrations"
	"Sobra_Ai_Back-end/internal/reports"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

type recordingSender struct {
	devices []Device
	failure error
}

func (s *recordingSender) Send(_ context.Context, d Device) error {
	s.devices = append(s.devices, d)
	return s.failure
}
func TestWidgetSyncIntegration(t *testing.T) {
	dsn := os.Getenv("WIDGET_TEST_DSN")
	if !strings.Contains(dsn, "host=127.0.0.1 ") || !strings.Contains(dsn, "dbname=sobraai_widget_test ") {
		t.Fatal("disposable local WIDGET_TEST_DSN required")
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("DROP SCHEMA public CASCADE; CREATE SCHEMA public").Error; err != nil {
		t.Fatal(err)
	}
	if err := migrations.Up(db); err != nil {
		t.Fatal(err)
	}
	if err := migrations.Validate(db); err != nil {
		t.Fatal(err)
	}
	owner := auth.User{Name: "Widget owner", Email: "widget-owner@example.test", Password: "unused"}
	other := auth.User{Name: "Other", Email: "widget-other@example.test", Password: "unused"}
	for _, u := range []*auth.User{&owner, &other} {
		if err := db.Create(u).Error; err != nil {
			t.Fatal(err)
		}
	}
	previous := database.DB
	database.DB = db
	t.Cleanup(func() { database.DB = previous })
	gin.SetMode(gin.TestMode)
	router := gin.New()
	service := Service{DB: db}
	group := router.Group("/api", func(c *gin.Context) {
		c.Set("user_id", owner.ID)
		c.Set("session_expires_at", time.Now().Add(time.Hour))
		c.Next()
	})
	service.Register(group)
	reports.RegisterWidgetRoutes(service.ReadGroup(router.Group("/api")))
	call := func(method, path, token, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Authorization", token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w
	}
	register := func() string {
		w := call("PUT", "/api/widgets/device", "", `{"installation_id":"synthetic-installation-0001","platform":"android","push_token":"synthetic-push"}`)
		if w.Code != 200 {
			t.Fatalf("register %d %s", w.Code, w.Body)
		}
		var body struct {
			Token string `json:"widget_token"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return "Widget " + body.Token
	}
	token := register()
	if err := db.Create(&incomes.Income{UserID: owner.ID, Source: "salario", Amount: 100, Month: 12, Year: 2026}).Error; err != nil {
		t.Fatal(err)
	}
	w := call("GET", "/api/widgets/data/summary?month=12&year=2026", token, "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"total_income":100`) {
		t.Fatalf("summary %d %s", w.Code, w.Body)
	}
	snapshotResponse := call("GET", "/api/widgets/data/snapshot?month=12&year=2026", token, "")
	if snapshotResponse.Code != 200 || !strings.Contains(snapshotResponse.Body.String(), `"available":"R$ 100,00"`) || !strings.Contains(snapshotResponse.Body.String(), `"status":"premium_required"`) {
		t.Fatalf("snapshot %d %s", snapshotResponse.Code, snapshotResponse.Body)
	}
	if destination := os.Getenv("WIDGET_CONTRACT_OUT"); destination != "" {
		if err := os.WriteFile(destination, snapshotResponse.Body.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if w := call("GET", "/api/widgets/data/categories?month=12&year=2026", token, ""); w.Code != 403 {
		t.Fatalf("premium leak %d", w.Code)
	}
	if w := call("POST", "/api/widgets/data/summary", token, `{}`); w.Code == 200 {
		t.Fatal("write allowed")
	}
	var before int64
	db.Table("widget_revisions").Select("revision").Where("user_id=?", owner.ID).Scan(&before)
	rollback := errors.New("rollback")
	_ = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&incomes.Income{UserID: owner.ID, Source: "va", Amount: 20, Month: 12, Year: 2026}).Error; err != nil {
			t.Fatal(err)
		}
		return rollback
	})
	var after int64
	db.Table("widget_revisions").Select("revision").Where("user_id=?", owner.ID).Scan(&after)
	if before != after {
		t.Fatal("rolled-back change produced push")
	}
	sender := &recordingSender{}
	if err := DispatchOnce(context.Background(), db, sender); err != nil {
		t.Fatal(err)
	}
	if len(sender.devices) != 1 || sender.devices[0].UserID != owner.ID {
		t.Fatalf("unexpected deliveries %+v", sender.devices)
	}
	if err := DispatchOnce(context.Background(), db, sender); err != nil || len(sender.devices) != 1 {
		t.Fatal("duplicate dispatch")
	}
	if w := call("PUT", "/api/widgets/data/push", token, `{"push_token":"synthetic-push"}`); w.Code != 200 {
		t.Fatal("push update failed")
	}
	if err := DispatchOnce(context.Background(), db, sender); err != nil || len(sender.devices) != 1 {
		t.Fatal("identical push registration caused a refresh loop")
	}
	replacement := register()
	if w := call("GET", "/api/widgets/data/summary?month=12&year=2026", token, ""); w.Code != 401 {
		t.Fatal("rotated credential accepted")
	}
	if w := call("DELETE", "/api/widgets/data/device", replacement, ""); w.Code != 200 {
		t.Fatal("revoke failed")
	}
	if w := call("GET", "/api/widgets/data/summary?month=12&year=2026", replacement, ""); w.Code != 401 {
		t.Fatal("revoked credential accepted")
	}
	token = register()
	var device Device
	if err := db.Where("installation_id=?", "synthetic-installation-0001").Take(&device).Error; err != nil {
		t.Fatal(err)
	}
	if device.ExpiresAt.After(time.Now().Add(time.Hour + 3*time.Second)) {
		t.Fatal("widget grant extended the login session")
	}
	if err := db.Create(&incomes.Income{UserID: other.ID, Source: "salario", Amount: 900, Month: 12, Year: 2026}).Error; err != nil {
		t.Fatal(err)
	}
	if w := call("GET", "/api/widgets/data/snapshot?month=12&year=2026&user_id="+fmt.Sprint(other.ID), token, ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"available":"R$ 100,00"`) {
		t.Fatal("widget crossed account boundary")
	}
	sender = &recordingSender{failure: errors.New("synthetic temporary failure")}
	if err := DispatchOnce(context.Background(), db, sender); err != nil {
		t.Fatal(err)
	}
	var attempts int
	db.Table("widget_devices").Select("attempts").Where("id=?", device.ID).Scan(&attempts)
	if attempts != 1 || len(sender.devices) != 1 {
		t.Fatal("failed push was not retried")
	}
	if err := DispatchOnce(context.Background(), db, sender); err != nil || len(sender.devices) != 1 {
		t.Fatal("backoff ignored")
	}
	db.Exec("UPDATE widget_devices SET next_attempt_at=now() WHERE id=?", device.ID)
	sender.failure = nil
	if err := DispatchOnce(context.Background(), db, sender); err != nil || len(sender.devices) != 2 {
		t.Fatal("push recovery failed")
	}
	if err := db.Model(&auth.User{}).Where("id=?", owner.ID).Update("access_blocked", true).Error; err != nil {
		t.Fatal(err)
	}
	if w := call("GET", "/api/widgets/data/snapshot?month=12&year=2026", token, ""); w.Code != 401 {
		t.Fatal("blocked user accessed widget data")
	}
	if err := DispatchOnce(context.Background(), db, sender); err != nil || len(sender.devices) != 3 {
		t.Fatal("blocked account did not receive invalidation")
	}
	db.Exec("UPDATE widget_devices SET expires_at=now()-interval '1 minute' WHERE id=?", device.ID)
	db.Model(&auth.User{}).Where("id=?", owner.ID).Update("access_blocked", false)
	if w := call("GET", "/api/widgets/data/snapshot?month=12&year=2026", token, ""); w.Code != 401 {
		t.Fatal("expired widget credential accepted")
	}
	if err := DispatchOnce(context.Background(), db, sender); err != nil || len(sender.devices) != 3 {
		t.Fatal("expired installation received push")
	}

}
