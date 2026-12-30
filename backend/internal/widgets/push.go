package widgets

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"gorm.io/gorm"
	"io"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

var ErrPushUnavailable = errors.New("push dos widgets não configurado")
var ErrPushTokenInvalid = errors.New("push token revogado")

type Sender interface {
	Send(context.Context, Device) error
}
type PushSender struct {
	Client                         *http.Client
	FCMTokens                      oauth2.TokenSource
	FCMProject                     string
	APNsKey                        *ecdsa.PrivateKey
	APNsKeyID, APNsTeam, APNsTopic string
	APNsSandboxTopic               string
}

func NewSenderFromEnv() (*PushSender, error) {
	s := &PushSender{Client: &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	if path := os.Getenv("WIDGET_FCM_CREDENTIALS_FILE"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, errors.New("credencial FCM ilegível")
		}
		cfg, err := google.JWTConfigFromJSON(data, "https://www.googleapis.com/auth/firebase.messaging")
		if err != nil {
			return nil, errors.New("credencial FCM inválida")
		}
		s.FCMProject = os.Getenv("WIDGET_FCM_PROJECT_ID")
		if !regexp.MustCompile(`^[a-z][a-z0-9-]{4,62}$`).MatchString(s.FCMProject) {
			return nil, errors.New("WIDGET_FCM_PROJECT_ID inválido")
		}
		cfg.TokenURL = google.JWTTokenURL
		s.FCMTokens = oauth2.ReuseTokenSource(nil, cfg.TokenSource(context.WithValue(context.Background(), oauth2.HTTPClient, s.Client)))
	}
	if path := os.Getenv("WIDGET_APNS_KEY_FILE"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, errors.New("chave APNs ilegível")
		}
		s.APNsKey, err = jwt.ParseECPrivateKeyFromPEM(data)
		if err != nil {
			return nil, errors.New("chave APNs inválida")
		}
		s.APNsSandboxTopic = os.Getenv("WIDGET_APNS_SANDBOX_TOPIC")
		s.APNsKeyID, s.APNsTeam, s.APNsTopic = os.Getenv("WIDGET_APNS_KEY_ID"), os.Getenv("WIDGET_APNS_TEAM_ID"), os.Getenv("WIDGET_APNS_TOPIC")
		if s.APNsKeyID == "" || s.APNsTeam == "" || s.APNsTopic == "" || strings.ContainsAny(s.APNsTopic+s.APNsKeyID+s.APNsTeam+s.APNsSandboxTopic, "\r\n") {
			return nil, errors.New("configuração APNs incompleta")
		}
	}
	return s, nil
}
func (s *PushSender) Send(ctx context.Context, d Device) error {
	var endpoint, bearer string
	var payload any
	if d.Platform == "android" {
		if s.FCMTokens == nil {
			return ErrPushUnavailable
		}
		token, err := s.FCMTokens.Token()
		if err != nil {
			return errors.New("autenticação FCM indisponível")
		}
		bearer = token.AccessToken
		endpoint = "https://fcm.googleapis.com/v1/projects/" + s.FCMProject + "/messages:send"
		payload = map[string]any{"message": map[string]any{"token": d.PushToken, "data": map[string]string{"type": "widget_refresh"}, "android": map[string]any{"priority": "normal", "ttl": "3600s", "collapse_key": "widget_refresh"}}}
	} else {
		if s.APNsKey == nil {
			return ErrPushUnavailable
		}
		token := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{"iss": s.APNsTeam, "iat": time.Now().Unix()})
		token.Header["kid"] = s.APNsKeyID
		var err error
		bearer, err = token.SignedString(s.APNsKey)
		if err != nil {
			return errors.New("assinatura APNs indisponível")
		}
		if !regexp.MustCompile(`^[a-fA-F0-9]{32,512}$`).MatchString(d.PushToken) {
			return ErrPushTokenInvalid
		}
		host := "https://api.push.apple.com"
		if d.PushEnvironment == "sandbox" {
			host = "https://api.sandbox.push.apple.com"
		}
		endpoint = host + "/3/device/" + d.PushToken
		if d.Platform == "ios_widget" {
			payload = map[string]any{"aps": map[string]any{"content-changed": true}}
		} else {
			payload = map[string]any{"aps": map[string]int{"content-available": 1}}
		}
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "bearer "+bearer)
	req.Header.Set("Content-Type", "application/json")
	if d.Platform != "android" {
		topic, kind := s.APNsTopic, "background"
		if d.PushEnvironment == "sandbox" && s.APNsSandboxTopic != "" {
			topic = s.APNsSandboxTopic
		}
		if d.Platform == "ios_widget" {
			topic += ".push-type.widgets"
			kind = "widgets"
		}
		req.Header.Set("apns-topic", topic)
		req.Header.Set("apns-push-type", kind)
		req.Header.Set("apns-priority", "5")
		req.Header.Set("apns-collapse-id", "widget_refresh")
		req.Header.Set("apns-expiration", fmt.Sprint(time.Now().Add(time.Hour).Unix()))
	}
	client := s.Client
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return errors.New("envio push indisponível")
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 16384))
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	if d.Platform != "android" && (resp.StatusCode == 410 || bytes.Contains(body, []byte(`"BadDeviceToken"`))) {
		return ErrPushTokenInvalid
	}
	if d.Platform == "android" && bytes.Contains(body, []byte(`"UNREGISTERED"`)) {
		return ErrPushTokenInvalid
	}
	return fmt.Errorf("provedor push retornou HTTP %d", resp.StatusCode)
}
func DispatchOnce(ctx context.Context, db *gorm.DB, sender Sender) error {
	var devices []Device
	err := db.WithContext(ctx).Raw(`WITH pending AS (
 SELECT d.id,r.revision FROM widget_devices d JOIN widget_revisions r ON r.user_id=d.user_id JOIN users u ON u.id=d.user_id
 WHERE d.push_token<>'' AND d.expires_at>now() AND d.delivered_revision<r.revision
 AND d.next_attempt_at<=now() AND (d.lease_until IS NULL OR d.lease_until<now()) ORDER BY d.next_attempt_at LIMIT 16 FOR UPDATE OF d SKIP LOCKED
 ) UPDATE widget_devices d SET lease_until=now()+interval '10 minutes' FROM pending p WHERE d.id=p.id RETURNING d.*,p.revision`).Scan(&devices).Error
	if err != nil {
		return err
	}
	for _, d := range devices {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		sendErr := sender.Send(ctx, d)
		changes := map[string]any{"lease_until": nil, "next_attempt_at": time.Now().Add(retryDelay(d.Attempts)), "attempts": d.Attempts + 1}
		if sendErr == nil {
			changes["delivered_revision"] = d.Revision
			changes["attempts"] = 0
			changes["next_attempt_at"] = time.Now()
		}
		if errors.Is(sendErr, ErrPushTokenInvalid) {
			changes["push_token"] = ""
		}
		if errors.Is(sendErr, ErrPushUnavailable) {
			changes["next_attempt_at"] = time.Now().Add(5 * time.Minute)
		}
		if err := db.WithContext(ctx).Model(&Device{}).Where("id=? AND token_hash=? AND push_token=?", d.ID, d.TokenHash, d.PushToken).Updates(changes).Error; err != nil {
			return err
		}
	}
	return nil
}
func retryDelay(attempt int) time.Duration {
	if attempt < 0 {
		attempt = 0
	}
	if attempt > 8 {
		attempt = 8
	}
	return time.Duration(1<<attempt) * time.Minute
}
func StartDispatcher(ctx context.Context, db *gorm.DB, sender Sender) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := DispatchOnce(ctx, db, sender); err != nil && ctx.Err() == nil {
					log.Print("Falha na fila de widgets; nova tentativa será feita")
				}
			}
		}
	}()
	return done
}
