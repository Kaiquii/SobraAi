package premium

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

const (
	googlePlayProvider  = "google_play"
	googlePlayPackage   = "br.com.sobraai.app"
	googlePlayProduct   = "premium"
	googlePlayPublisher = "https://androidpublisher.googleapis.com/androidpublisher/v3/applications/" + googlePlayPackage
)

var (
	playBilling     *googlePlay
	errPlayPurchase = errors.New("compra do Google Play invalida para esta conta")
	errPlayProvider = errors.New("nao foi possivel consultar o Google Play")
)

type googlePlay struct {
	client    *http.Client
	pubsubURL string
	testOnly  bool
}

func ConfigureGooglePlayFromEnv() error {
	path := strings.TrimSpace(os.Getenv("GOOGLE_PLAY_BILLING_CREDENTIALS_FILE"))
	subscription := strings.TrimSpace(os.Getenv("GOOGLE_PLAY_BILLING_PUBSUB_SUBSCRIPTION"))
	if path == "" && subscription == "" {
		return nil
	}
	parts := strings.Split(subscription, "/")
	if path == "" || len(parts) != 4 || parts[0] != "projects" || parts[1] == "" || parts[2] != "subscriptions" || parts[3] == "" {
		return errors.New("configure a credencial e a subscription Pub/Sub do Google Play")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return errors.New("credencial de faturamento Google Play ilegivel")
	}
	credentials, err := google.CredentialsFromJSONWithType(context.Background(), data, google.ServiceAccount,
		"https://www.googleapis.com/auth/androidpublisher", "https://www.googleapis.com/auth/pubsub")
	if err != nil {
		return errors.New("credencial de faturamento Google Play invalida")
	}
	client := oauth2.NewClient(context.Background(), credentials.TokenSource)
	client.Timeout = 10 * time.Second
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	playBilling = &googlePlay{client: client, pubsubURL: "https://pubsub.googleapis.com/v1/projects/" +
		url.PathEscape(parts[1]) + "/subscriptions/" + url.PathEscape(parts[3]),
		testOnly: os.Getenv("GOOGLE_PLAY_BILLING_TEST_ONLY") == "true"}
	return nil
}

func (p *googlePlay) request(ctx context.Context, method, endpoint string, body any, result any) error {
	var payload []byte
	if body != nil {
		var err error
		payload, err = json.Marshal(body)
		if err != nil {
			return errPlayProvider
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, bytes.NewReader(payload))
	if err != nil {
		return errPlayProvider
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := p.client.Do(req)
	if err != nil {
		return errPlayProvider
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone {
		return errPlayPurchase
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return errPlayProvider
	}
	if result != nil && json.NewDecoder(http.MaxBytesReader(nil, res.Body, 1<<20)).Decode(result) != nil {
		return errPlayProvider
	}
	return nil
}

type playPurchase struct {
	State           string          `json:"subscriptionState"`
	Acknowledgement string          `json:"acknowledgementState"`
	Start           *time.Time      `json:"startTime"`
	Test            json.RawMessage `json:"testPurchase"`
	Identifiers     struct {
		Account string `json:"obfuscatedExternalAccountId"`
	} `json:"externalAccountIdentifiers"`
	Items []struct {
		Product string     `json:"productId"`
		Expiry  *time.Time `json:"expiryTime"`
		Offer   struct {
			Plan string `json:"basePlanId"`
		} `json:"offerDetails"`
	} `json:"lineItems"`
}

func (p playPurchase) subscription(plan string, testOnly bool) (Subscription, error) {
	s := Subscription{Plan: plan, Provider: googlePlayProvider}
	if (len(p.Test) != 0 && string(p.Test) != "null") != testOnly || len(p.Items) != 1 ||
		p.Items[0].Product != googlePlayProduct || p.Items[0].Offer.Plan != plan {
		return s, errPlayPurchase
	}
	switch p.State {
	case "SUBSCRIPTION_STATE_PENDING":
		s.Status = "pending"
	case "SUBSCRIPTION_STATE_ACTIVE", "SUBSCRIPTION_STATE_CANCELED", "SUBSCRIPTION_STATE_IN_GRACE_PERIOD":
		if p.Start == nil || p.Items[0].Expiry == nil || !p.Start.Before(*p.Items[0].Expiry) {
			return s, errPlayPurchase
		}
		s.Status = "active"
		if p.State == "SUBSCRIPTION_STATE_CANCELED" {
			s.Status = "canceled"
		}
		if p.State == "SUBSCRIPTION_STATE_IN_GRACE_PERIOD" {
			s.Status = "grace_period"
		}
		s.PaidFrom, s.PaidUntil = p.Start, p.Items[0].Expiry
	case "SUBSCRIPTION_STATE_ON_HOLD", "SUBSCRIPTION_STATE_PAUSED":
		s.Status = "paused"
	case "SUBSCRIPTION_STATE_EXPIRED", "SUBSCRIPTION_STATE_PENDING_PURCHASE_CANCELED":
		s.Status = "expired"
	default:
		return s, errPlayPurchase
	}
	return s, nil
}

func (p *googlePlay) purchase(ctx context.Context, token string) (playPurchase, error) {
	var purchase playPurchase
	err := p.request(ctx, http.MethodGet, googlePlayPublisher+"/purchases/subscriptionsv2/tokens/"+url.PathEscape(token), nil, &purchase)
	return purchase, err
}

func googlePlaySubscription(db *gorm.DB, userID uint, now time.Time) (*Subscription, error) {
	var subscription Subscription
	result := db.Raw(`SELECT plan, 'google_play' AS provider,
		CASE WHEN paid_until <= ? AND status IN ('active', 'grace_period', 'canceled') THEN 'expired' ELSE status END AS status,
		paid_from, paid_until FROM premium_google_play_purchases WHERE user_id = ? AND purchase_token IS NOT NULL
		ORDER BY CASE WHEN paid_from <= ? AND paid_until > ? THEN 0 ELSE 1 END, updated_at DESC LIMIT 1`,
		now, userID, now, now).Scan(&subscription)
	if result.Error != nil || result.RowsAffected == 0 {
		return nil, result.Error
	}
	return &subscription, nil
}

func googlePlayPurchaseOpen(db *gorm.DB, userID uint) (bool, error) {
	open, err := googlePlayOpenPurchases(db, userID)
	return len(open) > 0, err
}

type openPlayPurchase struct {
	AccountReference string
	Plan             string
	Status           string
	HasPurchaseToken bool
}

func googlePlayOpenPurchases(db *gorm.DB, userID uint) ([]openPlayPurchase, error) {
	var open []openPlayPurchase
	err := db.Raw(`SELECT account_reference, plan, status, purchase_token IS NOT NULL AS has_purchase_token
		FROM premium_google_play_purchases WHERE user_id = ? AND
		((status = 'creating' AND reserved_until > now()) OR status IN ('pending', 'active', 'grace_period', 'paused') OR
		(status = 'canceled' AND paid_until > now()))`, userID).Scan(&open).Error
	return open, err
}

func googlePlayStart(db *gorm.DB, userID uint, plan, email string) (string, error) {
	if plan != "monthly" && plan != "yearly" {
		return "", errPlayPurchase
	}
	mp, configured := billingConfig()
	var creating billingAttempt
	lookup := db.Where("user_id = ? AND status = 'creating'", userID).Take(&creating).Error
	if lookup != nil && !errors.Is(lookup, gorm.ErrRecordNotFound) {
		return "", lookup
	}
	if lookup == nil && configured {
		if err := mp.recoverCheckout(db, &creating, email); err != nil {
			return "", err
		}
	}
	key := rand.Text()
	blocked := false
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := lockBillingUser(tx, userID); err != nil {
			return err
		}
		access, err := LoadAccess(tx, userID)
		if err != nil {
			return err
		}
		if access.HasAccess {
			return errBillingConflict
		}
		open, err := googlePlayOpenPurchases(tx, userID)
		if err != nil {
			return err
		}
		if len(open) > 0 {
			if len(open) == 1 && open[0].Status == "creating" && !open[0].HasPurchaseToken && open[0].Plan == plan {
				key = open[0].AccountReference
				return nil
			}
			return errBillingConflict
		}
		var attempt billingAttempt
		err = tx.Where("user_id = ? AND status IN ?", userID, []string{"creating", "pending", "active", "paused"}).Take(&attempt).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
		case err != nil:
			return err
		case attempt.Status == "creating":
			return errCheckoutCreating
		case attempt.Status != "pending" || !configured:
			return errBillingConflict
		default:
			if err := mp.closeUnusedCheckout(tx, &attempt); err != nil {
				return err
			}
			if attempt.Status != "canceled" {
				blocked = true
				return nil
			}
		}
		return tx.Exec(`INSERT INTO premium_google_play_purchases (account_reference, user_id, plan, reserved_until)
			VALUES (?, ?, ?, now() + interval '30 minutes')`, key, userID, plan).Error
	})
	if err != nil {
		return "", err
	}
	if blocked {
		return "", errBillingConflict
	}
	return key, err
}

func (p *googlePlay) reconcile(db *gorm.DB, token string, expectedUser uint) error {
	if len(token) == 0 || len(token) > 2048 || strings.ContainsAny(token, " /\\\r\n\t") {
		return errPlayPurchase
	}
	db = db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)})
	ctx := db.Statement.Context
	initial, err := p.purchase(ctx, token)
	if err != nil {
		return err
	}
	var row struct {
		UserID        uint
		Plan          string
		PurchaseToken *string
	}
	if err := db.Table("premium_google_play_purchases").Where("account_reference = ?", initial.Identifiers.Account).Take(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errPlayPurchase
		}
		return err
	}
	if expectedUser != 0 && row.UserID != expectedUser {
		return errPlayPurchase
	}
	return db.Transaction(func(tx *gorm.DB) error {
		if err := lockBillingUser(tx, row.UserID); err != nil {
			return err
		}
		if err := tx.Table("premium_google_play_purchases").Where("account_reference = ?", initial.Identifiers.Account).Take(&row).Error; err != nil {
			return err
		}
		if row.PurchaseToken != nil && *row.PurchaseToken != token {
			return errPlayPurchase
		}
		latest, err := p.purchase(ctx, token)
		if err != nil {
			return err
		}
		if latest.Identifiers.Account != initial.Identifiers.Account {
			return errPlayPurchase
		}
		state, err := latest.subscription(row.Plan, p.testOnly)
		if err != nil {
			return err
		}
		if state.PaidFrom != nil && latest.Acknowledgement != "ACKNOWLEDGEMENT_STATE_ACKNOWLEDGED" {
			if latest.Acknowledgement != "ACKNOWLEDGEMENT_STATE_PENDING" {
				return errPlayPurchase
			}
			if err := p.request(ctx, http.MethodPost, googlePlayPublisher+"/purchases/subscriptions/"+googlePlayProduct+"/tokens/"+url.PathEscape(token)+":acknowledge", struct{}{}, nil); err != nil {
				return err
			}
		}
		return tx.Exec(`UPDATE premium_google_play_purchases SET purchase_token = ?, status = ?, paid_from = ?, paid_until = ?, updated_at = now()
			WHERE account_reference = ?`, token, state.Status, state.PaidFrom, state.PaidUntil, latest.Identifiers.Account).Error
	})
}
