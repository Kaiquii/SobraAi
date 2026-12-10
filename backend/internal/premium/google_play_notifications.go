package premium

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"gorm.io/gorm"
)

func StartGooglePlayNotifications(ctx context.Context, db *gorm.DB) <-chan struct{} {
	done := make(chan struct{})
	if playBilling == nil {
		close(done)
		return done
	}
	go func() {
		defer close(done)
		timer := time.NewTimer(0)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
				if err := playBilling.pullNotifications(ctx, db); err != nil && ctx.Err() == nil {
					log.Print("Google Play: falha ao reconciliar notificacoes de assinatura")
				}
				timer.Reset(5 * time.Second)
			}
		}
	}()
	return done
}

func (p *googlePlay) pullNotifications(ctx context.Context, db *gorm.DB) error {
	var response struct {
		Received []struct {
			AckID   string `json:"ackId"`
			Message struct {
				Data []byte `json:"data"`
			} `json:"message"`
		} `json:"receivedMessages"`
	}
	if err := p.request(ctx, http.MethodPost, p.pubsubURL+":pull", struct {
		MaxMessages       int  `json:"maxMessages"`
		ReturnImmediately bool `json:"returnImmediately"`
	}{10, true}, &response); err != nil {
		return err
	}
	var acknowledged []string
	var failed error
	for _, message := range response.Received {
		var event struct {
			Package      string `json:"packageName"`
			Subscription struct {
				Token string `json:"purchaseToken"`
			} `json:"subscriptionNotification"`
			Voided struct {
				Token string `json:"purchaseToken"`
			} `json:"voidedPurchaseNotification"`
		}
		if json.Unmarshal(message.Message.Data, &event) == nil && event.Package == googlePlayPackage {
			token := event.Subscription.Token
			if token == "" {
				token = event.Voided.Token
			}
			if token != "" {
				err := p.reconcile(db.WithContext(ctx), token, 0)
				if err != nil && !errors.Is(err, errPlayPurchase) {
					failed = err
					continue
				}
			}
		}
		acknowledged = append(acknowledged, message.AckID)
	}
	if len(acknowledged) != 0 {
		if err := p.request(ctx, http.MethodPost, p.pubsubURL+":acknowledge", map[string][]string{"ackIds": acknowledged}, nil); err != nil {
			return err
		}
	}
	return failed
}
