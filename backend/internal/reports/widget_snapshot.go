package reports

import (
	"Sobra_Ai_Back-end/internal/database"
	"Sobra_Ai_Back-end/internal/premium"
	"database/sql"
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"
)

func widgetMoney(amount float64) string {
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return "Valor indisponível"
	}
	cents := math.Round(math.Abs(amount) * 100)
	integer := fmt.Sprintf("%.0f", math.Floor(cents/100))
	for i := len(integer) - 3; i > 0; i -= 3 {
		integer = integer[:i] + "." + integer[i:]
	}
	sign := ""
	if amount < 0 {
		sign = "-"
	}
	return fmt.Sprintf("%sR$ %s,%02d", sign, integer, int64(math.Mod(cents, 100)))
}
func getWidgetSnapshot(c *gin.Context) {
	month, e1 := strconv.Atoi(c.Query("month"))
	year, e2 := strconv.Atoi(c.Query("year"))
	if e1 != nil || e2 != nil || month < 1 || month > 12 || year < 2000 || year > 9999 {
		c.JSON(400, gin.H{"error": "Período inválido"})
		return
	}
	userID := c.GetUint("user_id")
	var snapshot gin.H
	err := database.DB.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		data, err := loadMonthlySummary(c.Request.Context(), tx, userID, month, year)
		if err != nil {
			return err
		}
		updated := time.Now().UnixMilli()
		values := []gin.H{}
		for _, source := range []struct{ id, label, key string }{{"salary", "Salário", "restante_salario"}, {"advance", "Adiantamento", "restante_adiantamento"}, {"extra", "Renda extra", "restante_renda_extra"}, {"va", "VA", "restante_va"}, {"vr", "VR", "restante_vr"}} {
			amount := data[source.key].(float64)
			values = append(values, gin.H{"id": source.id, "label": source.label, "remaining": widgetMoney(amount), "negative": amount < 0})
		}
		excluded := []string{}
		if data["exclude_va_from_available"] == true {
			excluded = append(excluded, "VA")
		}
		if data["exclude_vr_from_available"] == true {
			excluded = append(excluded, "VR")
		}
		caption := ""
		if len(excluded) > 0 {
			caption = "Disponível sem " + strings.Join(excluded, " e ")
		}
		categories := gin.H{"status": "unavailable", "updatedAt": int64(0), "items": []gin.H{}}
		access, err := premium.LoadAccess(tx, userID)
		if err != nil {
			return err
		}
		if !access.HasAccess {
			categories["status"] = "premium_required"
		} else {
			rows, err := loadCategorySummary(tx, userID, month, year)
			if err != nil {
				return err
			}
			sort.Slice(rows, func(i, j int) bool {
				if rows[i].TotalAmount == rows[j].TotalAmount {
					return rows[i].CategoryID < rows[j].CategoryID
				}
				return rows[i].TotalAmount > rows[j].TotalAmount
			})
			if len(rows) > 3 {
				rows = rows[:3]
			}
			items := []gin.H{}
			for _, row := range rows {
				items = append(items, gin.H{"id": row.CategoryID, "name": row.CategoryName, "amount": strings.TrimSuffix(widgetMoney(row.TotalAmount), ",00"), "negative": row.TotalAmount < 0})
			}
			categories = gin.H{"status": "ready", "updatedAt": updated, "items": items}
		}
		snapshot = gin.H{"version": 1, "status": "ready", "month": month, "year": year, "updatedAt": updated, "available": widgetMoney(data["total_geral_disponivel"].(float64)), "availableNegative": data["total_geral_disponivel"].(float64) < 0,
			"income": strings.TrimSuffix(widgetMoney(data["total_income"].(float64)), ",00"), "expense": strings.TrimSuffix(widgetMoney(data["total_expense"].(float64)), ",00"), "excludedBenefits": caption, "sources": values, "categoryData": categories}
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		c.JSON(503, gin.H{"error": "Não foi possível atualizar o widget"})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.JSON(200, snapshot)
}
