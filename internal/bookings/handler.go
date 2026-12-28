package bookings

import (
	"errors"
	"net/http"
	"strconv"

	"alquilerbackend/internal/models"
	"alquilerbackend/internal/pagination"

	"github.com/labstack/echo/v5"
)

const contextUserIDKey = "auth_user_id"
const contextUserRoleKey = "auth_user_role"

type ErrorResponse struct {
	Message string `json:"message"`
}
type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

// Create godoc
// @Summary Crear reserva (solo alquiler)
// @Tags bookings
// @Accept json
// @Produce json
// @Param request body CreateRequest true "Datos de reserva"
// @Success 201 {object} Response
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Security BearerAuth
// @Router /api/v1/bookings [post]
func (h *Handler) Create(c *echo.Context) error {
	userID, err := currentUserID(c)
	if err != nil {
		return err
	}
	var req CreateRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "JSON inválido")
	}
	res, err := h.service.Create(c.Request().Context(), userID, req)
	if err != nil {
		return mapError(err)
	}
	return c.JSON(http.StatusCreated, res)
}

// ListMine godoc
// @Summary Listar mis reservas realizadas
// @Tags bookings
// @Produce json
// @Success 200 {array} Response
// @Security BearerAuth
// @Router /api/v1/me/bookings [get]
func (h *Handler) ListMine(c *echo.Context) error {
	userID, err := currentUserID(c)
	if err != nil {
		return err
	}
	p := pagination.FromContext(c)
	res, err := h.service.ListMine(c.Request().Context(), userID, p)
	if err != nil {
		return mapError(err)
	}
	return c.JSON(http.StatusOK, res)
}

// ListReceived godoc
// @Summary Listar reservas recibidas en mis publicaciones
// @Tags bookings
// @Produce json
// @Success 200 {array} Response
// @Security BearerAuth
// @Router /api/v1/me/bookings/received [get]
func (h *Handler) ListReceived(c *echo.Context) error {
	userID, err := currentUserID(c)
	if err != nil {
		return err
	}
	p := pagination.FromContext(c)
	res, err := h.service.ListForOwner(c.Request().Context(), userID, p)
	if err != nil {
		return mapError(err)
	}
	return c.JSON(http.StatusOK, res)
}

// UpdateStatus godoc
// @Summary Cambiar estado de reserva
// @Tags bookings
// @Accept json
// @Produce json
// @Param id path int true "ID"
// @Param request body StatusRequest true "Estado"
// @Success 200 {object} Response
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Security BearerAuth
// @Router /api/v1/bookings/{id}/status [patch]
func (h *Handler) UpdateStatus(c *echo.Context) error {
	userID, err := currentUserID(c)
	if err != nil {
		return err
	}
	id64, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id64 == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "id inválido")
	}
	var req StatusRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "JSON inválido")
	}
	role, _ := c.Get(contextUserRoleKey).(string)
	res, err := h.service.UpdateStatus(c.Request().Context(), uint(id64), userID, role == models.UserRoleAdmin, req)
	if err != nil {
		return mapError(err)
	}
	return c.JSON(http.StatusOK, res)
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
	case errors.Is(err, ErrForbidden):
		return echo.NewHTTPError(http.StatusForbidden, err.Error())
	case errors.Is(err, ErrConflict):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	default:
		return echo.NewHTTPError(http.StatusInternalServerError, "error interno del servidor").Wrap(err)
	}
}
