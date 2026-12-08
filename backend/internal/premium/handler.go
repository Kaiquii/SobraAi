package premium

import (
	"Sobra_Ai_Back-end/internal/database"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(rg *gin.RouterGroup) {
	group := rg.Group("/premium")
	group.GET("/access", func(c *gin.Context) {
		if access, ok := currentAccess(c); ok {
			c.Header("Cache-Control", "no-store")
			c.JSON(http.StatusOK, access)
		}
	})
	registerBillingRoutes(group)
}

func RequireAccess(c *gin.Context) {
	access, ok := currentAccess(c)
	if !ok {
		return
	}
	if !access.HasAccess {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"code": "premium_required", "error": "Este recurso exige acesso Premium",
		})
		return
	}
	c.Next()
}

func currentAccess(c *gin.Context) (Access, bool) {
	value, _ := c.Get("user_id")
	userID, ok := value.(uint)
	if !ok || userID == 0 {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Usuario nao identificado"})
		return Access{}, false
	}
	access, err := LoadAccess(database.DB.WithContext(c.Request.Context()), userID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Usuario nao encontrado"})
		return Access{}, false
	}
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Erro ao consultar acesso Premium"})
		return Access{}, false
	}
	return access, true
}
