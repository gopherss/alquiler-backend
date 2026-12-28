package auth

import (
	"errors"
	"net/http"

	"alquilerbackend/internal/profiles"

	"github.com/labstack/echo/v5"
)

type ErrorResponse struct {
	Message string `json:"message"`
}

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Register godoc
// @Summary Registrar usuario con perfil
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Datos de registro y perfil"
// @Success 201 {object} AuthResponse
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Router /api/v1/auth/register [post]
func (h *Handler) Register(c *echo.Context) error {
	var req RegisterRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "JSON inválido")
	}

	response, err := h.service.Register(c.Request().Context(), req)
	if err != nil {
		return h.mapError(err)
	}

	return c.JSON(http.StatusCreated, response)
}

// Login godoc
// @Summary Iniciar sesión
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Credenciales"
// @Success 200 {object} AuthResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /api/v1/auth/login [post]
func (h *Handler) Login(c *echo.Context) error {
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "JSON inválido")
	}

	response, err := h.service.Login(c.Request().Context(), req)
	if err != nil {
		return h.mapError(err)
	}

	return c.JSON(http.StatusOK, response)
}

// Refresh godoc
// @Summary Renovar access token con refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RefreshRequest true "Refresh token"
// @Success 200 {object} AuthResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Router /api/v1/auth/refresh [post]
func (h *Handler) Refresh(c *echo.Context) error {
	var req RefreshRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "JSON inválido")
	}
	response, err := h.service.Refresh(c.Request().Context(), req.RefreshToken)
	if err != nil {
		return h.mapError(err)
	}
	return c.JSON(http.StatusOK, response)
}

// Logout godoc
// @Summary Cerrar sesión y revocar refresh token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LogoutRequest true "Refresh token"
// @Success 200 {object} map[string]string
// @Router /api/v1/auth/logout [post]
func (h *Handler) Logout(c *echo.Context) error {
	var req LogoutRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "JSON inválido")
	}
	if err := h.service.Logout(c.Request().Context(), req.RefreshToken); err != nil {
		return h.mapError(err)
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "sesión cerrada"})
}

// Me godoc
// @Summary Obtener usuario autenticado
// @Tags auth
// @Produce json
// @Success 200 {object} UserResponse
// @Failure 401 {object} ErrorResponse
// @Security BearerAuth
// @Router /api/v1/auth/me [get]
func (h *Handler) Me(c *echo.Context) error {
	userID, ok := c.Get(ContextUserIDKey).(uint)
	if !ok || userID == 0 {
		return echo.NewHTTPError(http.StatusUnauthorized, "token inválido")
	}

	user, err := h.service.GetByID(c.Request().Context(), userID)
	if err != nil {
		return h.mapError(err)
	}

	return c.JSON(http.StatusOK, user)
}

// ChangePassword godoc
// @Summary Cambiar contraseña
// @Tags auth
// @Accept json
// @Produce json
// @Param request body ChangePasswordRequest true "Contraseña actual y nueva"
// @Success 200 {object} map[string]string
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Security BearerAuth
// @Router /api/v1/auth/password [patch]
func (h *Handler) ChangePassword(c *echo.Context) error {
	userID, ok := c.Get(ContextUserIDKey).(uint)
	if !ok || userID == 0 {
		return echo.NewHTTPError(http.StatusUnauthorized, "token inválido")
	}

	var req ChangePasswordRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "JSON inválido")
	}

	if err := h.service.ChangePassword(c.Request().Context(), userID, req); err != nil {
		return h.mapError(err)
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "contraseña actualizada"})
}

func (h *Handler) mapError(err error) error {
	switch {
	case errors.Is(err, ErrValidation), errors.Is(err, profiles.ErrValidation):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrEmailInUse), errors.Is(err, profiles.ErrDNIInUse):
		return echo.NewHTTPError(http.StatusConflict, err.Error())
	case errors.Is(err, ErrInvalidCredentials):
		return echo.NewHTTPError(http.StatusUnauthorized, err.Error())
	case errors.Is(err, ErrUserDisabled), errors.Is(err, ErrForbidden):
		return echo.NewHTTPError(http.StatusForbidden, err.Error())
	case errors.Is(err, profiles.ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	default:
		return echo.NewHTTPError(http.StatusInternalServerError, "error interno del servidor").Wrap(err)
	}
}
