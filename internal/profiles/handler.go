package profiles

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
)

const contextUserIDKey = "auth_user_id"

type ErrorResponse struct {
	Message string `json:"message"`
}

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// GetMe godoc
// @Summary Obtener perfil del usuario autenticado
// @Tags profile
// @Produce json
// @Success 200 {object} Response
// @Failure 401 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Security BearerAuth
// @Router /api/v1/me/profile [get]
func (h *Handler) GetMe(c *echo.Context) error {
	userID, err := currentUserID(c)
	if err != nil {
		return err
	}

	response, err := h.service.Get(c.Request().Context(), userID)
	if err != nil {
		return mapError(err)
	}

	return c.JSON(http.StatusOK, response)
}

// UpdateMe godoc
// @Summary Crear o actualizar perfil del usuario autenticado
// @Tags profile
// @Accept json
// @Produce json
// @Param request body SaveRequest true "Datos de perfil"
// @Success 200 {object} Response
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Security BearerAuth
// @Router /api/v1/me/profile [patch]
func (h *Handler) UpdateMe(c *echo.Context) error {
	userID, err := currentUserID(c)
	if err != nil {
		return err
	}

	var req SaveRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "JSON inválido")
	}

	response, err := h.service.Upsert(c.Request().Context(), userID, req)
	if err != nil {
		return mapError(err)
	}

	return c.JSON(http.StatusOK, response)
}

func currentUserID(c *echo.Context) (uint, error) {
	userID, ok := c.Get(contextUserIDKey).(uint)
	if !ok || userID == 0 {
		return 0, echo.NewHTTPError(http.StatusUnauthorized, "token inválido")
	}
	return userID, nil
}

func mapError(err error) error {
	switch {
	case errors.Is(err, ErrValidation):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case errors.Is(err, ErrDNIInUse):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	default:
		return echo.NewHTTPError(http.StatusInternalServerError, "error interno del servidor").Wrap(err)
	}
}
