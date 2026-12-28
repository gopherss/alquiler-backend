package auth

import (
	"net/http"
	"strings"

	"alquilerbackend/internal/models"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

const (
	ContextUserIDKey   = "auth_user_id"
	ContextUserRoleKey = "auth_user_role"
)

func RequireAuth(secret string, db *gorm.DB) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			header := strings.TrimSpace(c.Request().Header.Get("Authorization"))
			if header == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "token requerido")
			}

			tokenString, ok := strings.CutPrefix(header, "Bearer ")
			if !ok || strings.TrimSpace(tokenString) == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "token inválido")
			}

			claims, err := parseToken(strings.TrimSpace(tokenString), secret)
			if err != nil || claims.UserID == 0 {
				return echo.NewHTTPError(http.StatusUnauthorized, "token inválido o expirado")
			}

			var user models.User
			if err := db.WithContext(c.Request().Context()).Select("id", "role", "status").First(&user, claims.UserID).Error; err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "token inválido")
			}
			if user.Status != models.UserStatusActive {
				return echo.NewHTTPError(http.StatusForbidden, "usuario deshabilitado")
			}

			c.Set(ContextUserIDKey, claims.UserID)
			c.Set(ContextUserRoleKey, user.Role)
			return next(c)
		}
	}
}

func RequireAdmin() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			role, _ := c.Get(ContextUserRoleKey).(string)
			if role != models.UserRoleAdmin {
				return echo.NewHTTPError(http.StatusForbidden, "acceso solo para administrador")
			}
			return next(c)
		}
	}
}
