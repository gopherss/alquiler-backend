package server

import (
	"errors"
	"net/http"
	"time"

	"alquilerbackend/internal/admin"
	"alquilerbackend/internal/auth"
	"alquilerbackend/internal/bookings"
	"alquilerbackend/internal/config"
	"alquilerbackend/internal/listings"
	"alquilerbackend/internal/profiles"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"golang.org/x/time/rate"
	"gorm.io/gorm"
)

func NewRouter(cfg config.Config, db *gorm.DB) (*echo.Echo, error) {
	e := echo.New()
	e.HTTPErrorHandler = httpErrorHandler

	globalLimiter := newRateLimiter(rate.Every(100*time.Millisecond), 30) // 10 req/s, burst 30
	authLimiter := newRateLimiter(rate.Every(1*time.Second), 8)           // auth: 1 req/s, burst 8

	e.Use(
		middleware.RequestLogger(),
		middleware.Recover(),
		middleware.BodyLimit(12<<20),
		rateLimitMiddleware(globalLimiter),
		middleware.CORSWithConfig(middleware.CORSConfig{
			AllowOrigins: cfg.AllowedOrigins,
			AllowMethods: []string{
				http.MethodGet,
				http.MethodPost,
				http.MethodPut,
				http.MethodPatch,
				http.MethodDelete,
				http.MethodOptions,
			},
			AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
			MaxAge:       3600,
		}),
	)

	e.GET("/", home)
	e.GET("/health", health)
	e.GET("/swagger/*", swaggerUI)
	e.Static("/uploads", cfg.UploadDir)

	authService := auth.NewService(db, cfg.JWTSecret, cfg.JWTExpiration, cfg.RefreshTTL)
	authHandler := auth.NewHandler(authService)

	profileService := profiles.NewService(db)
	profileHandler := profiles.NewHandler(profileService)

	adminService := admin.NewService(db)
	adminHandler := admin.NewHandler(adminService)

	imageStore, err := listings.NewImageStore(cfg)
	if err != nil {
		return nil, err
	}
	listingsService := listings.NewService(db)
	listingsHandler := listings.NewHandler(listingsService, imageStore)

	bookingsService := bookings.NewService(db)
	bookingsHandler := bookings.NewHandler(bookingsService)

	authMW := auth.RequireAuth(cfg.JWTSecret, db)

	api := e.Group("/api/v1")
	authRate := rateLimitMiddleware(authLimiter)
	api.POST("/auth/register", authHandler.Register, authRate)
	api.POST("/auth/login", authHandler.Login, authRate)
	api.POST("/auth/refresh", authHandler.Refresh, authRate)
	api.POST("/auth/logout", authHandler.Logout, authRate)
	api.GET("/auth/me", authHandler.Me, authMW)
	api.PATCH("/auth/password", authHandler.ChangePassword, authMW, authRate)
	api.GET("/me/profile", profileHandler.GetMe, authMW)
	api.PATCH("/me/profile", profileHandler.UpdateMe, authMW)

	api.GET("/contact", adminHandler.GetContactEmail)

	api.GET("/listings", listingsHandler.ListPublic)
	api.GET("/listings/:id", listingsHandler.GetByID)
	api.POST("/listings", listingsHandler.Create, authMW)
	api.PATCH("/listings/:id", listingsHandler.Update, authMW)
	api.DELETE("/listings/:id", listingsHandler.Delete, authMW)
	api.POST("/listings/:id/images", listingsHandler.UploadImages, authMW)
	api.GET("/me/listings", listingsHandler.ListMine, authMW)

	api.POST("/bookings", bookingsHandler.Create, authMW)
	api.GET("/me/bookings", bookingsHandler.ListMine, authMW)
	api.GET("/me/bookings/received", bookingsHandler.ListReceived, authMW)
	api.PATCH("/bookings/:id/status", bookingsHandler.UpdateStatus, authMW)

	adminGroup := api.Group("/admin", authMW, auth.RequireAdmin())
	adminGroup.GET("/users", adminHandler.ListUsers)
	adminGroup.PATCH("/users/:id/status", adminHandler.UpdateUserStatus)

	return e, nil
}

// health godoc
// @Summary Healthcheck
// @Tags system
// @Produce json
// @Success 200 {object} map[string]string
// @Router /health [get]
func health(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

func home(c *echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"name":    "AlquilerPeru API",
		"health":  "/health",
		"swagger": "/swagger/index.html",
	})
}

func httpErrorHandler(c *echo.Context, err error) {
	if resp, errResp := echo.UnwrapResponse(c.Response()); errResp == nil && resp.Committed {
		return
	}

	status := http.StatusInternalServerError
	message := "error interno del servidor"

	var sc echo.HTTPStatusCoder
	if errors.As(err, &sc) {
		status = sc.StatusCode()
		if text := http.StatusText(status); text != "" {
			message = text
		}
	}

	var httpErr *echo.HTTPError
	if errors.As(err, &httpErr) && httpErr.Message != "" {
		message = httpErr.Message
	}

	if err := c.JSON(status, map[string]string{"message": message}); err != nil {
		c.Logger().Error("failed to write error response", "error", err)
	}
}
