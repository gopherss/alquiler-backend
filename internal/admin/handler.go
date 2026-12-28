package admin

import (
	"errors"
	"net/http"
	"strconv"

	"alquilerbackend/internal/pagination"

	"github.com/labstack/echo/v5"
)

type ErrorResponse struct {
	Message string `json:"message"`
}

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

// GetContactEmail godoc
// @Summary Correo de contacto del administrador
// @Tags system
// @Produce json
// @Success 200 {object} ContactResponse
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/contact [get]
func (h *Handler) GetContactEmail(c *echo.Context) error {
	contact, err := h.service.GetContactEmail(c.Request().Context())
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "contacto no disponible")
		}
		return echo.NewHTTPError(http.StatusInternalServerError, "error interno del servidor").Wrap(err)
	}
	return c.JSON(http.StatusOK, contact)
}

// ListUsers godoc
// @Summary Listar usuarios
// @Tags admin
// @Produce json
// @Success 200 {array} UserResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Security BearerAuth
// @Router /api/v1/admin/users [get]
func (h *Handler) ListUsers(c *echo.Context) error {
	p := pagination.FromContext(c)
	users, err := h.service.ListUsers(c.Request().Context(), p)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "error interno del servidor").Wrap(err)
	}
	return c.JSON(http.StatusOK, users)
}

// UpdateUserStatus godoc
// @Summary Activar o deshabilitar usuario
// @Tags admin
// @Accept json
// @Produce json
// @Param id path int true "ID de usuario"
// @Param request body StatusRequest true "Nuevo estado"
// @Success 200 {object} UserResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Security BearerAuth
// @Router /api/v1/admin/users/{id}/status [patch]
func (h *Handler) UpdateUserStatus(c *echo.Context) error {
	id64, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id64 == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, "id inválido")
	}
	var req StatusRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "JSON inválido")
	}

	user, err := h.service.UpdateStatus(c.Request().Context(), uint(id64), req)
	if err != nil {
		switch {
		case errors.Is(err, ErrValidation):
			return echo.NewHTTPError(http.StatusBadRequest, err.Error())
		case errors.Is(err, ErrNotFound):
			return echo.NewHTTPError(http.StatusNotFound, err.Error())
		default:
			return echo.NewHTTPError(http.StatusInternalServerError, "error interno del servidor").Wrap(err)
		}
	}
	return c.JSON(http.StatusOK, user)
}
