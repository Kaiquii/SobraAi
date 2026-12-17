package premium

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

func googlePlayOffer(c *gin.Context) {
	db, user := billingUser(c)
	if db == nil {
		return
	}
	access, err := LoadAccess(db, user)
	if err != nil {
		writePlayError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"available": playBilling != nil, "access": access, "product_id": googlePlayProduct})
}

func googlePlayCheckout(c *gin.Context) {
	db, user := billingUser(c)
	if db == nil {
		return
	}
	if playBilling == nil {
		writePlayError(c, errPlayProvider)
		return
	}
	var body struct {
		Plan string `json:"plan"`
	}
	if c.ShouldBindJSON(&body) != nil {
		writePlayError(c, errPlayPurchase)
		return
	}
	key, err := googlePlayStart(db, user, body.Plan, c.GetString("user_email"))
	if err != nil {
		writePlayError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"account_reference": key})
}

func googlePlayConfirm(c *gin.Context) {
	db, user := billingUser(c)
	if db == nil {
		return
	}
	if playBilling == nil {
		writePlayError(c, errPlayProvider)
		return
	}
	var body struct {
		Token string `json:"purchase_token"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	if c.ShouldBindJSON(&body) != nil {
		writePlayError(c, errPlayPurchase)
		return
	}
	if err := playBilling.reconcile(db, body.Token, user); err != nil {
		writePlayError(c, err)
		return
	}
	access, err := LoadAccess(db, user)
	if err != nil {
		writePlayError(c, err)
		return
	}
	c.JSON(http.StatusOK, access)
}

func googlePlayRelease(c *gin.Context) {
	db, user := billingUser(c)
	if db == nil {
		return
	}
	var body struct {
		Reference string `json:"account_reference"`
	}
	if c.ShouldBindJSON(&body) != nil || len(body.Reference) == 0 || len(body.Reference) > 64 {
		writePlayError(c, errPlayPurchase)
		return
	}
	if err := db.Exec(`UPDATE premium_google_play_purchases SET status = 'canceled', updated_at = now()
		WHERE user_id = ? AND account_reference = ? AND status = 'creating' AND purchase_token IS NULL`, user, body.Reference).Error; err != nil {
		writePlayError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}

func writePlayError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, errPlayPurchase):
		c.JSON(http.StatusBadRequest, gin.H{"code": "invalid_play_purchase", "error": "Compra do Google Play invalida para esta conta"})
	case errors.Is(err, errPlayProvider):
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Google Play temporariamente indisponivel"})
	default:
		writeBillingError(c, err)
	}
}
