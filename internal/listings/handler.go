package listings

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"alquilerbackend/internal/models"
	"alquilerbackend/internal/pagination"

	"github.com/labstack/echo/v5"
)

const contextUserIDKey = "auth_user_id"
const contextUserRoleKey = "auth_user_role"

type ErrorResponse struct {
	Message string `json:"message"`
}

type Handler struct {
	service *Service
	store   ImageStore
}

func NewHandler(service *Service, store ImageStore) *Handler {
	return &Handler{service: service, store: store}
}

// Create godoc
// @Summary Crear publicación (alquiler o venta)
// @Tags listings
// @Accept json
// @Produce json
// @Param request body CreateRequest true "Datos de publicación"
// @Success 201 {object} Response
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Security BearerAuth
// @Router /api/v1/listings [post]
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

// ListPublic godoc
// @Summary Listar publicaciones publicadas con filtros y paginación
// @Tags listings
// @Produce json
// @Param operation_type query string false "rent o sale"
// @Param property_type query string false "Tipo de inmueble"
// @Param region query string false "Región"
// @Param province query string false "Provincia"
// @Param district query string false "Distrito"
// @Param min_price query number false "Precio mínimo"
// @Param max_price query number false "Precio máximo"
// @Param bedrooms query int false "Dormitorios mínimos"
// @Param bathrooms query int false "Baños mínimos"
// @Param q query string false "Búsqueda por título o dirección"
// @Param start_date query string false "Fecha inicio YYYY-MM-DD"
// @Param end_date query string false "Fecha fin YYYY-MM-DD"
// @Param page query int false "Página"
// @Param limit query int false "Tamaño de página (máx 100)"
// @Success 200 {object} pagination.Result[Response]
// @Router /api/v1/listings [get]
func (h *Handler) ListPublic(c *echo.Context) error {
	p := pagination.FromContext(c)
	f := ListFilter{
		OperationType: c.QueryParam("operation_type"),
		PropertyType:  c.QueryParam("property_type"),
		Region:        c.QueryParam("region"),
		Province:      c.QueryParam("province"),
		District:      c.QueryParam("district"),
		Query:         strings.TrimSpace(c.QueryParam("q")),
		StartDate:     c.QueryParam("start_date"),
		EndDate:       c.QueryParam("end_date"),
	}
	var err error
	if v := c.QueryParam("min_price"); v != "" {
		f.MinPrice, err = strconv.ParseFloat(v, 64)
		if err != nil || f.MinPrice < 0 {
			return echo.NewHTTPError(http.StatusBadRequest, "min_price inválido")
		}
	}
	if v := c.QueryParam("max_price"); v != "" {
		f.MaxPrice, err = strconv.ParseFloat(v, 64)
		if err != nil || f.MaxPrice < 0 {
			return echo.NewHTTPError(http.StatusBadRequest, "max_price inválido")
		}
	}
	if v := c.QueryParam("bedrooms"); v != "" {
		f.Bedrooms, err = strconv.Atoi(v)
		if err != nil || f.Bedrooms < 0 {
			return echo.NewHTTPError(http.StatusBadRequest, "bedrooms inválido")
		}
	}
	if v := c.QueryParam("bathrooms"); v != "" {
		f.Bathrooms, err = strconv.Atoi(v)
		if err != nil || f.Bathrooms < 0 {
			return echo.NewHTTPError(http.StatusBadRequest, "bathrooms inválido")
		}
	}
	res, err := h.service.ListPublic(c.Request().Context(), f, p)
	if err != nil {
		return mapError(err)
	}
	return c.JSON(http.StatusOK, res)
}

// GetByID godoc
// @Summary Obtener publicación por ID
// @Tags listings
// @Produce json
// @Param id path int true "ID"
// @Success 200 {object} Response
// @Failure 404 {object} ErrorResponse
// @Router /api/v1/listings/{id} [get]
func (h *Handler) GetByID(c *echo.Context) error {
	id, err := parseID(c)
	if err != nil {
		return err
	}
	res, err := h.service.GetByID(c.Request().Context(), id)
	if err != nil {
		return mapError(err)
	}
	return c.JSON(http.StatusOK, res)
}

// ListMine godoc
// @Summary Listar mis publicaciones
// @Tags listings
// @Produce json
// @Success 200 {array} Response
// @Security BearerAuth
// @Router /api/v1/me/listings [get]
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

// Update godoc
// @Summary Actualizar publicación propia (o admin)
// @Tags listings
// @Accept json
// @Produce json
// @Param id path int true "ID"
// @Param request body UpdateRequest true "Datos"
// @Success 200 {object} Response
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Security BearerAuth
// @Router /api/v1/listings/{id} [patch]
func (h *Handler) Update(c *echo.Context) error {
	userID, err := currentUserID(c)
	if err != nil {
		return err
	}
	id, err := parseID(c)
	if err != nil {
		return err
	}
	var req UpdateRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "JSON inválido")
	}
	role, _ := c.Get(contextUserRoleKey).(string)
	res, err := h.service.Update(c.Request().Context(), id, userID, role == models.UserRoleAdmin, req)
	if err != nil {
		return mapError(err)
	}
	return c.JSON(http.StatusOK, res)
}

// UploadImages godoc
// @Summary Subir fotos de una publicación
// @Tags listings
// @Accept multipart/form-data
// @Produce json
// @Param id path int true "ID"
// @Param images formData file true "Imágenes (jpg, png, webp, máx 5MB c/u; se convierten a WebP)"
// @Success 200 {object} Response
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Security BearerAuth
// @Router /api/v1/listings/{id}/images [post]
func (h *Handler) UploadImages(c *echo.Context) error {
	userID, err := currentUserID(c)
	if err != nil {
		return err
	}
	id, err := parseID(c)
	if err != nil {
		return err
	}
	form, err := c.MultipartForm()
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "formulario multipart inválido")
	}
	files := form.File["images"]
	if len(files) == 0 || len(files) > 10 {
		return echo.NewHTTPError(http.StatusBadRequest, "envía entre 1 y 10 imágenes")
	}
	urls := make([]string, 0, len(files))
	for _, fh := range files {
		if fh.Size > 5<<20 {
			h.cleanupUploads(c.Request().Context(), urls)
			return echo.NewHTTPError(http.StatusBadRequest, "cada imagen debe pesar menos de 5MB")
		}
		ext := strings.ToLower(filepath.Ext(fh.Filename))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
			h.cleanupUploads(c.Request().Context(), urls)
			return echo.NewHTTPError(http.StatusBadRequest, "formato no permitido (jpg, png o webp)")
		}
		src, err := fh.Open()
		if err != nil {
			h.cleanupUploads(c.Request().Context(), urls)
			return echo.NewHTTPError(http.StatusBadRequest, "no se pudo leer la imagen")
		}
		raw, readErr := io.ReadAll(io.LimitReader(src, 5<<20+1))
		_ = src.Close()
		if readErr != nil {
			h.cleanupUploads(c.Request().Context(), urls)
			return echo.NewHTTPError(http.StatusBadRequest, "no se pudo leer la imagen")
		}
		converted, err := convertToWebP(raw)
		if err != nil {
			h.cleanupUploads(c.Request().Context(), urls)
			return echo.NewHTTPError(http.StatusBadRequest, "imagen inválida").Wrap(err)
		}
		buf := make([]byte, 16)
		if _, err := rand.Read(buf); err != nil {
			h.cleanupUploads(c.Request().Context(), urls)
			return echo.NewHTTPError(http.StatusInternalServerError, "error interno del servidor").Wrap(err)
		}
		name := hex.EncodeToString(buf) + ".webp"
		url, err := h.store.Save(c.Request().Context(), name, converted)
		if err != nil {
			h.cleanupUploads(c.Request().Context(), urls)
			return echo.NewHTTPError(http.StatusInternalServerError, "no se pudo guardar la imagen").Wrap(err)
		}
		urls = append(urls, url)
	}
	role, _ := c.Get(contextUserRoleKey).(string)
	res, err := h.service.AddImages(c.Request().Context(), id, userID, role == models.UserRoleAdmin, urls)
	if err != nil {
		h.cleanupUploads(c.Request().Context(), urls)
		return mapError(err)
	}
	return c.JSON(http.StatusOK, res)
}

// Delete godoc
// @Summary Eliminar publicación propia (o admin)
// @Tags listings
// @Success 204 "No Content"
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Security BearerAuth
// @Router /api/v1/listings/{id} [delete]
func (h *Handler) Delete(c *echo.Context) error {
	userID, err := currentUserID(c)
	if err != nil {
		return err
	}
	id, err := parseID(c)
	if err != nil {
		return err
	}
	role, _ := c.Get(contextUserRoleKey).(string)
	if err := h.service.Delete(c.Request().Context(), id, userID, role == models.UserRoleAdmin); err != nil {
		return mapError(err)
	}
	return c.NoContent(http.StatusNoContent)
}

func (h *Handler) cleanupUploads(ctx context.Context, urls []string) {
	for _, u := range urls {
		_ = h.store.Delete(ctx, u)
	}
}

func currentUserID(c *echo.Context) (uint, error) {
	userID, ok := c.Get(contextUserIDKey).(uint)
	if !ok || userID == 0 {
		return 0, echo.NewHTTPError(http.StatusUnauthorized, "token inválido")
	}
	return userID, nil
}

func parseID(c *echo.Context) (uint, error) {
	id64, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id64 == 0 {
		return 0, echo.NewHTTPError(http.StatusBadRequest, "id inválido")
	}
	return uint(id64), nil
}

func mapError(err error) error {
	switch {
	case errors.Is(err, ErrValidation):
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrNotFound):
		return echo.NewHTTPError(http.StatusNotFound, err.Error())
	case errors.Is(err, ErrForbidden):
		return echo.NewHTTPError(http.StatusForbidden, err.Error())
	default:
		return echo.NewHTTPError(http.StatusInternalServerError, "error interno del servidor").Wrap(err)
	}
}
