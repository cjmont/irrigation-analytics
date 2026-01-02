
package main

import (
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"irrigation-analytics/internal/config"
	"irrigation-analytics/internal/controller"
	"irrigation-analytics/internal/middleware"
	"irrigation-analytics/internal/repository"
	"irrigation-analytics/internal/service"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func main() {
	// 1. Cargar configuración
	cfg := config.Load()

	// 2. Inicializar logger
	logger := initLogger(cfg)
	defer logger.Sync()

	logger.Info("starting irrigation analytics service",
		zap.String("environment", cfg.Environment),
		zap.String("port", cfg.ServerPort),
	)

	// 3. Conectar a base de datos
	db, err := initDatabase(cfg, logger)
	if err != nil {
		logger.Fatal("failed to initialize database", zap.Error(err))
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	// 4. Ejecutar migraciones
	if err := repository.MigrateModels(db); err != nil {
		logger.Fatal("failed to run migrations", zap.Error(err))
	}
	logger.Info("database migrations completed")

	// 5. Inicializar capas (Dependency Injection)
	irrigationRepo := repository.NewIrrigationRepository(db)
	irrigationService := service.NewIrrigationService(irrigationRepo, logger)
	irrigationController := controller.NewIrrigationController(irrigationService, logger)

	// 6. Configurar router
	router := setupRouter(cfg, logger, irrigationController)

	// 7. Configurar servidor HTTP
	server := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 8. Iniciar servidor en goroutine
	go func() {
		logger.Info("server listening", zap.String("addr", server.Addr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server failed", zap.Error(err))
		}
	}()

	// 9. Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")
	logger.Info("server stopped")
}

// initLogger - Inicializa el logger según el entorno
func initLogger(cfg *config.Config) *zap.Logger {
	var loggerConfig zap.Config

	if cfg.Environment == "development" {
		loggerConfig = zap.NewDevelopmentConfig()
		loggerConfig.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	} else {
		loggerConfig = zap.NewProductionConfig()
	}

	level, err := zapcore.ParseLevel(cfg.LogLevel)
	if err != nil {
		level = zapcore.InfoLevel
	}
	loggerConfig.Level = zap.NewAtomicLevelAt(level)

	logger, err := loggerConfig.Build()
	if err != nil {
		fmt.Printf("failed to initialize logger: %v\n", err)
		return zap.NewNop()
	}

	return logger
}

// initDatabase - Inicializa conexión a PostgreSQL
func initDatabase(cfg *config.Config, logger *zap.Logger) (*gorm.DB, error) {
	var gormLogLevel gormlogger.LogLevel
	if cfg.Environment == "development" {
		gormLogLevel = gormlogger.Info
	} else {
		gormLogLevel = gormlogger.Error
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormLogLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database connection: %w", err)
	}

	// Configurar pool de conexiones
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logger.Info("database connection established")
	return db, nil
}

// setupRouter - Configura rutas de Gin
func setupRouter(cfg *config.Config, logger *zap.Logger, irrigationCtrl *controller.IrrigationController) *gin.Engine {
	// Modo según entorno
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Middlewares globales
	router.Use(middleware.RecoveryMiddleware(logger))
	router.Use(middleware.LoggingMiddleware(logger))
	router.Use(middleware.MetricsMiddleware())
	router.Use(middleware.CORSMiddleware())

	// Endpoints de salud y métricas
	router.GET("/health", irrigationCtrl.HealthCheck)
	router.GET("/metrics", func(c *gin.Context) {
		c.JSON(http.StatusOK, middleware.GetMetrics().GetStats())
	})

	// API v1
	v1 := router.Group("/v1")
	{
		farms := v1.Group("/farms")
		{
			// GET /v1/farms/:farm_id/irrigation/analytics
			farms.GET("/:farm_id/irrigation/analytics", irrigationCtrl.GetIrrigationAnalytics)

			// POST - Crear evento de riego (NUEVO)
			farms.POST("/:farm_id/irrigation", irrigationCtrl.CreateIrrigationData)
		}
	}

	return router
}
