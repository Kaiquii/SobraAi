package auth

import (
	"Sobra_Ai_Back-end/internal/database"
	"Sobra_Ai_Back-end/internal/premium"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	errAdminCourtesy   = errors.New("Nao e permitido alterar a cortesia de um administrador")
	errUnsupportedRole = errors.New("O cargo atual do usuario nao pode ser alterado por esta rota")
)

func getUserPremiumAccessByAdmin(c *gin.Context) {
	id, ok := premiumTargetID(c)
	if !ok {
		return
	}
	access, err := premium.LoadAccess(database.DB.WithContext(c.Request.Context()), id)
	if err != nil {
		writeAdminPremiumError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, access)
}

func promoteUserToPremiumByAdmin(c *gin.Context) { changePremiumCourtesy(c, true) }

func revokeUserPremiumByAdmin(c *gin.Context) { changePremiumCourtesy(c, false) }

func changePremiumCourtesy(c *gin.Context, grant bool) {
	adminID, ok := currentAdminID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Administrador nao identificado"})
		return
	}
	id, ok := premiumTargetID(c)
	if !ok {
		return
	}

	var user User
	var access premium.Access
	role, message := "user", "Cortesia Premium removida"
	if grant {
		role, message = "premium", "Cortesia Premium concedida"
	}
	err := database.DB.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&user, id).Error; err != nil {
			return err
		}
		switch strings.ToLower(user.Role) {
		case "admin":
			return errAdminCourtesy
		case "user", "premium":
		default:
			return errUnsupportedRole
		}
		if err := writeCourtesy(tx, id, adminID, grant); err != nil {
			return err
		}
		// Keep the legacy display role in sync for the current Admin and apps.
		if user.Role != role {
			if err := tx.Model(&user).Update("role", role).Error; err != nil {
				return err
			}
		}
		var err error
		access, err = premium.LoadAccess(tx, id)
		return err
	})
	if err != nil {
		writeAdminPremiumError(c, err)
		return
	}
	response := accessUserResponse(user.ID, user.Name, user.Email, role, user.AccessBlocked, user.AccessBlockedAt)
	response["premium_access"] = access
	c.JSON(http.StatusOK, gin.H{"message": message, "user": response})
}

func writeCourtesy(tx *gorm.DB, userID, adminID uint, grant bool) error {
	if grant {
		return tx.Exec(`
			INSERT INTO premium_courtesies (user_id, source, granted_by, granted_at)
			VALUES (?, 'admin', ?, statement_timestamp())
			ON CONFLICT (user_id) WHERE revoked_at IS NULL DO NOTHING`, userID, adminID).Error
	}
	return tx.Exec(`
		UPDATE premium_courtesies SET revoked_by = ?, revoked_at = statement_timestamp()
		WHERE user_id = ? AND revoked_at IS NULL`, adminID, userID).Error
}

func premiumTargetID(c *gin.Context) (uint, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, strconv.IntSize-1)
	if err != nil || id == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario nao encontrado"})
		return 0, false
	}
	return uint(id), true
}

func writeAdminPremiumError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "Usuario nao encontrado"})
	case errors.Is(err, errAdminCourtesy):
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
	case errors.Is(err, errUnsupportedRole):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erro ao gerenciar acesso Premium"})
	}
}
