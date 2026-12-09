package premium

import (
	"Sobra_Ai_Back-end/internal/database"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func registerBillingRoutes(group *gin.RouterGroup) {
	group.GET("/billing", getBilling)
	group.POST("/checkout", createCheckout)
	group.GET("/checkout/:id", getCheckout)
	group.POST("/checkout/:id/resume", resumeCheckout)
	group.POST("/checkout/:id/cancel", cancelCheckout)
}

func RegisterWebhook(rg *gin.RouterGroup) {
	rg.POST("/premium/webhooks/mercado-pago", mercadoPagoWebhook)
}

func billingUser(c *gin.Context) (*gorm.DB, uint) {
	c.Header("Cache-Control", "no-store")
	value, _ := c.Get("user_id")
	userID, ok := value.(uint)
	if !ok || userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Usuario nao identificado"})
		return nil, 0
	}
	return database.DB.WithContext(c.Request.Context()), userID
}

func getBilling(c *gin.Context) {
	db, userID := billingUser(c)
	if db == nil {
		return
	}
	attempt, err := recentCheckout(db, userID)
	if err != nil {
		writeBillingError(c, err)
		return
	}
	mp, configured := billingConfig()
	if configured && attempt != nil {
		if err := mp.recoverCheckout(db, attempt, c.GetString("user_email")); err != nil {
			writeBillingError(c, err)
			return
		}
	}
	access, err := LoadAccess(db, userID)
	if err != nil {
		writeBillingError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"plans": billingPlans, "available": configured && checkoutCreationEnabled(), "access": access, "checkout": attempt})
}

func createCheckout(c *gin.Context) {
	db, userID := billingUser(c)
	if db == nil {
		return
	}
	mp, configured := billingConfig()
	if !configured || !checkoutCreationEnabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Checkout temporariamente indisponivel"})
		return
	}
	var req checkoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Plano, origem ou canal invalido"})
		return
	}
	email := c.GetString("user_email")
	if email == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Conta de compra nao identificada"})
		return
	}
	attempt, err := mp.startCheckout(db, userID, email, req)
	if err != nil {
		writeBillingError(c, err)
		return
	}
	c.JSON(http.StatusOK, attempt)
}

func getCheckout(c *gin.Context) {
	db, userID := billingUser(c)
	if db == nil {
		return
	}
	var attempt billingAttempt
	if err := db.Take(&attempt, "id = ? AND user_id = ?", c.Param("id"), userID).Error; err != nil {
		writeBillingError(c, err)
		return
	}
	if mp, available := billingConfig(); available {
		if err := mp.recoverCheckout(db, &attempt, c.GetString("user_email")); err != nil {
			writeBillingError(c, err)
			return
		}
	}
	result, err := readCheckoutResult(db, attempt)
	if err != nil {
		writeBillingError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func resumeCheckout(c *gin.Context) {
	db, userID := billingUser(c)
	if db == nil {
		return
	}
	var origin checkoutOrigin
	if err := c.ShouldBindJSON(&origin); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Origem ou canal invalido"})
		return
	}
	var attempt billingAttempt
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := lockBillingUser(tx, userID); err != nil {
			return err
		}
		if err := tx.Take(&attempt, "id = ? AND user_id = ?", c.Param("id"), userID).Error; err != nil {
			return err
		}
		return updateCheckoutOrigin(tx, &attempt, origin)
	})
	if err != nil {
		writeBillingError(c, err)
		return
	}
	c.JSON(http.StatusOK, attempt)
}

func cancelCheckout(c *gin.Context) {
	db, userID := billingUser(c)
	if db == nil {
		return
	}
	mp, enabled := billingConfig()
	if !enabled {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "Gerenciamento de assinatura temporariamente indisponivel"})
		return
	}
	id := c.Param("id")
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := lockBillingUser(tx, userID); err != nil {
			return err
		}
		var attempt billingAttempt
		if err := tx.Take(&attempt, "id = ? AND user_id = ?", id, userID).Error; err != nil {
			return err
		}
		if attempt.Status == "canceled" || attempt.Status == "failed" {
			return nil
		}
		if attempt.ProviderID == nil || !validProviderID(*attempt.ProviderID) {
			return errCheckoutCreating
		}
		path := "/preapproval/" + *attempt.ProviderID
		var provider providerSubscription
		if err := mp.request(c.Request.Context(), http.MethodPut, path, map[string]string{"status": "cancelled"}, &provider); err != nil {
			return err
		}
		status, err := resultStatus(provider.Status)
		if err != nil || status != "canceled" {
			return errInvalidProviderData
		}
		if err := applyProviderSubscription(tx, &attempt, provider); err != nil {
			return err
		}
		if attempt.Status != "canceled" {
			return errInvalidProviderData
		}
		return projectSubscription(tx, userID)
	})
	if err != nil {
		writeBillingError(c, err)
		return
	}
	getCheckout(c)
}

func writeBillingError(c *gin.Context, err error) {
	var providerErr providerStatusError
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Compra nao encontrada"})
	case errors.Is(err, errCheckoutCreating):
		c.JSON(http.StatusConflict, gin.H{"code": "checkout_creating", "error": err.Error()})
	case errors.Is(err, errBillingConflict):
		c.JSON(http.StatusConflict, gin.H{"code": "checkout_conflict", "error": err.Error()})
	case errors.As(err, &providerErr) || errors.Is(err, errInvalidProviderData):
		c.JSON(http.StatusBadGateway, gin.H{"error": "Nao foi possivel confirmar a operacao no Mercado Pago"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Nao foi possivel consultar ou atualizar a assinatura"})
	}
}

func validWebhookSignature(secret, signature, requestID, id string) bool {
	if requestID == "" || strings.ContainsAny(requestID, ":;\r\n") || !validProviderID(id) {
		return false
	}
	fields := make(map[string]string, 2)
	for _, item := range strings.Split(signature, ",") {
		key, value, _ := strings.Cut(strings.TrimSpace(item), "=")
		if _, duplicate := fields[key]; duplicate {
			return false
		}
		fields[key] = value
	}
	if _, err := strconv.ParseUint(fields["ts"], 10, 64); err != nil {
		return false
	}
	received, err := hex.DecodeString(fields["v1"])
	if err != nil || len(received) != sha256.Size {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("id:" + strings.ToLower(id) + ";request-id:" + requestID + ";ts:" + fields["ts"] + ";"))
	return hmac.Equal(received, mac.Sum(nil))
}

func mercadoPagoWebhook(c *gin.Context) {
	mp, enabled := billingConfig()
	if !enabled {
		c.Status(http.StatusServiceUnavailable)
		return
	}
	id := c.Query("data.id")
	if !validWebhookSignature(mp.secret, c.GetHeader("x-signature"), c.GetHeader("x-request-id"), id) {
		c.Status(http.StatusUnauthorized)
		return
	}
	var event struct {
		Type string `json:"type"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	if err := c.ShouldBindJSON(&event); err != nil {
		c.Status(http.StatusBadRequest)
		return
	}
	db := database.DB.WithContext(c.Request.Context())
	var err error
	switch event.Type {
	case "subscription_preapproval":
		err = mp.reconcileSubscription(db, id, nil, nil)
	case "subscription_authorized_payment", "payment":
		resourceID, parseErr := strconv.ParseInt(id, 10, 64)
		if parseErr != nil || resourceID <= 0 {
			c.Status(http.StatusBadRequest)
			return
		}
		if event.Type == "payment" {
			err = mp.reconcilePayment(db, resourceID)
		} else {
			err = mp.reconcileInvoice(db, resourceID)
		}
	}
	if err != nil {
		// Mercado Pago retries non-successful notifications.
		c.Status(http.StatusServiceUnavailable)
		return
	}
	c.Status(http.StatusOK)
}
