package widgets

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type Device struct {
	ID                uint
	InstallationID    string
	UserID            uint
	Platform          string
	TokenHash         string
	ExpiresAt         time.Time
	PushToken         string
	PushEnvironment   string
	DeliveredRevision int64
	Attempts          int
	Revision          int64 `gorm:"->"`
}

func (Device) TableName() string { return "widget_devices" }

type Service struct{ DB *gorm.DB }

var installationPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{16,80}$`)

type registration struct {
	InstallationID  string `json:"installation_id"`
	Platform        string `json:"platform"`
	PushToken       string `json:"push_token"`
	PushEnvironment string `json:"push_environment"`
}

func (s Service) Register(r *gin.RouterGroup) { r.PUT("/widgets/device", s.register) }
func (s Service) ReadGroup(r *gin.RouterGroup) *gin.RouterGroup {
	group := r.Group("/widgets/data", s.authenticate)
	group.DELETE("/device", s.revoke)
	group.PUT("/push", s.updatePush)
	return group
}
func digest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
func newToken() (string, error) {
	bytes := make([]byte, 32)
	_, err := rand.Read(bytes)
	return hex.EncodeToString(bytes), err
}
func validRegistration(req registration) bool {
	return installationPattern.MatchString(req.InstallationID) &&
		(req.Platform == "android" || req.Platform == "ios" || req.Platform == "ios_widget") &&
		len(req.PushToken) <= 4096 && !strings.ContainsAny(req.PushToken, "\r\n") &&
		(req.PushEnvironment == "production" || req.PushEnvironment == "sandbox")
}
func (s Service) register(c *gin.Context) {
	var req registration
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(400, gin.H{"error": "Registro de widget inválido"})
		return
	}
	if req.PushEnvironment == "" {
		req.PushEnvironment = "production"
	}
	if !validRegistration(req) {
		c.JSON(400, gin.H{"error": "Registro de widget inválido"})
		return
	}
	token, err := newToken()
	if err != nil {
		c.JSON(500, gin.H{"error": "Não foi possível registrar o widget"})
		return
	}
	userID := c.GetUint("user_id")
	expires, validSession := c.Get("session_expires_at")
	sessionExpiry, validExpiry := expires.(time.Time)
	if !validSession || !validExpiry || !sessionExpiry.After(time.Now()) {
		c.JSON(401, gin.H{"error": "Sessão do widget expirada"})
		return
	}
	if maximum := time.Now().Add(90 * 24 * time.Hour); sessionExpiry.After(maximum) {
		sessionExpiry = maximum
	}
	err = s.DB.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`INSERT INTO widget_revisions(user_id) VALUES(?) ON CONFLICT DO NOTHING`, userID).Error; err != nil {
			return err
		}
		return tx.Exec(`INSERT INTO widget_devices(installation_id,user_id,platform,token_hash,expires_at,push_token,push_environment)
   VALUES(?,?,?,?,?,?,?) ON CONFLICT(installation_id) DO UPDATE SET
   user_id=EXCLUDED.user_id,platform=EXCLUDED.platform,token_hash=EXCLUDED.token_hash,expires_at=EXCLUDED.expires_at,
   push_token=EXCLUDED.push_token,push_environment=EXCLUDED.push_environment,delivered_revision=0,
   next_attempt_at=now(),lease_until=NULL,attempts=0,updated_at=now()`,
			req.InstallationID, userID, req.Platform, digest(token), sessionExpiry, req.PushToken, req.PushEnvironment).Error
	})
	if err != nil {
		c.JSON(503, gin.H{"error": "Não foi possível registrar o widget"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(200, gin.H{"widget_token": token, "expires_at": sessionExpiry, "refresh_after_seconds": 1800})
}
func (s Service) authenticate(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	header := c.GetHeader("Authorization")
	if !strings.HasPrefix(header, "Widget ") || len(header) != 71 {
		c.AbortWithStatusJSON(401, gin.H{"error": "Autorização do widget inválida"})
		return
	}
	var device Device
	result := s.DB.WithContext(c.Request.Context()).Raw(`SELECT d.* FROM widget_devices d JOIN users u ON u.id=d.user_id
  WHERE d.token_hash=? AND d.expires_at>now() AND NOT u.access_blocked`, digest(strings.TrimPrefix(header, "Widget "))).Scan(&device)
	if result.Error != nil {
		c.AbortWithStatusJSON(503, gin.H{"error": "Não foi possível confirmar o widget"})
		return
	}
	if device.ID == 0 {
		c.AbortWithStatusJSON(401, gin.H{"error": "Autorização do widget expirada ou revogada"})
		return
	}
	c.Set("widget_device", device)
	c.Set("user_id", device.UserID)
	c.Next()
}
func (s Service) revoke(c *gin.Context) {
	device := c.MustGet("widget_device").(Device)
	if err := s.DB.WithContext(c.Request.Context()).Where("id=? AND token_hash=?", device.ID, device.TokenHash).Delete(&Device{}).Error; err != nil {
		c.JSON(503, gin.H{"error": "Não foi possível revogar o widget"})
		return
	}
	c.JSON(200, gin.H{"message": "Widget revogado"})
}
func (s Service) updatePush(c *gin.Context) {
	device := c.MustGet("widget_device").(Device)
	var req registration
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 8192)
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(400, gin.H{"error": "Push inválido"})
		return
	}
	req.InstallationID, req.Platform = device.InstallationID, device.Platform
	if req.PushEnvironment == "" {
		req.PushEnvironment = device.PushEnvironment
	}
	if !validRegistration(req) {
		c.JSON(400, gin.H{"error": "Push inválido"})
		return
	}
	if err := s.DB.WithContext(c.Request.Context()).Model(&Device{}).Where("id=? AND token_hash=? AND (push_token<>? OR push_environment<>?)", device.ID, device.TokenHash, req.PushToken, req.PushEnvironment).
		Updates(map[string]any{"push_token": req.PushToken, "push_environment": req.PushEnvironment, "delivered_revision": 0, "next_attempt_at": time.Now()}).Error; err != nil {
		c.JSON(503, gin.H{"error": "Não foi possível atualizar o push"})
		return
	}
	c.JSON(200, gin.H{"message": "Push atualizado"})
}
