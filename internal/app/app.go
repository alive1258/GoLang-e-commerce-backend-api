package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	echomiddleware "github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"

	"github.com/alive1258/commercecore/internal/config"
	"github.com/alive1258/commercecore/internal/database"
	"github.com/alive1258/commercecore/internal/middleware"
	"github.com/alive1258/commercecore/internal/modules/auth"
	"github.com/alive1258/commercecore/internal/modules/categories"
	"github.com/alive1258/commercecore/internal/modules/inventory"
	"github.com/alive1258/commercecore/internal/modules/orders"
	"github.com/alive1258/commercecore/internal/modules/products"
	"github.com/alive1258/commercecore/internal/modules/users"
)

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger, err := newLogger(cfg.App.Env)
	if err != nil {
		return fmt.Errorf("init logger: %w", err)
	}
	defer func() { _ = logger.Sync() }()

	db, err := database.NewPostgres(cfg.DB)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}

	rdb, err := database.NewRedis(cfg.Redis)
	if err != nil {
		return fmt.Errorf("connect redis: %w", err)
	}

	e := echo.New()
	e.HideBanner = true
	e.Validator = middleware.NewValidator()

	e.Use(echomiddleware.RequestID())
	e.Use(middleware.Recovery(logger))
	e.Use(middleware.Logger(logger))
	e.Use(echomiddleware.CORSWithConfig(echomiddleware.CORSConfig{
		AllowOrigins: cfg.App.CORSOrigins,
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete},
	}))

	// Health endpoints.
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	e.GET("/ready", func(c echo.Context) error {
		ctx, cancel := context.WithTimeout(c.Request().Context(), 2*time.Second)
		defer cancel()
		sqlDB, err := db.DB()
		if err != nil || sqlDB.PingContext(ctx) != nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "not ready"})
		}
		if rdb.Ping(ctx).Err() != nil {
			return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "not ready"})
		}
		return c.JSON(http.StatusOK, map[string]string{"status": "ready"})
	})

	api := e.Group("/api/v1")

	// Wire modules.
	authRepo := auth.NewRepository(db)
	authSvc := auth.NewService(authRepo, cfg.JWT)
	authHandler := auth.NewHandler(authSvc, cfg.JWT)
	auth.RegisterRoutes(api, authHandler, middleware.Auth(cfg.JWT), middleware.RequireRole)

	userRepo := users.NewRepository(db)
	userSvc := users.NewService(userRepo)
	userHandler := users.NewHandler(userSvc)
	users.RegisterRoutes(api, userHandler, middleware.Auth(cfg.JWT))

	catRepo := categories.NewRepository(db, rdb)
	catSvc := categories.NewService(catRepo)
	catHandler := categories.NewHandler(catSvc)
	categories.RegisterRoutes(api, catHandler, middleware.Auth(cfg.JWT), middleware.RequireRole)

	prodRepo := products.NewRepository(db, rdb)
	prodSvc := products.NewService(prodRepo)
	prodHandler := products.NewHandler(prodSvc)
	products.RegisterRoutes(api, prodHandler, middleware.Auth(cfg.JWT), middleware.RequireRole)

	invRepo := inventory.NewRepository(db)
	invSvc := inventory.NewService(invRepo, db)
	invHandler := inventory.NewHandler(invSvc)
	inventory.RegisterRoutes(api, invHandler, middleware.Auth(cfg.JWT), middleware.RequireRole)

	orderRepo := orders.NewRepository(db)
	orderSvc := orders.NewService(orderRepo, db, inventory.NewService(invRepo, db))
	orderHandler := orders.NewHandler(orderSvc)
	orders.RegisterRoutes(api, orderHandler, middleware.Auth(cfg.JWT), middleware.RequireRole)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.App.Port),
		Handler:           e,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info("server starting", zap.Int("port", cfg.App.Port))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(ctx)
}

func newLogger(env string) (*zap.Logger, error) {
	if env == "production" {
		return zap.NewProduction()
	}
	return zap.NewDevelopment()
}