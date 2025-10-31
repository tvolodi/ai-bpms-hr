package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"

	"github.com/tvolodi/ai-bpms-hr-service/internal/config"
	migration "github.com/tvolodi/ai-bpms-hr-service/internal/database"
	"github.com/tvolodi/ai-bpms-hr-service/internal/handlers"
	"github.com/tvolodi/ai-bpms-hr-service/internal/repositories"
	"github.com/tvolodi/ai-bpms-hr-service/internal/services"
	commonconfig "github.com/tvolodi/ai-bpms-shared/common/config"
	"github.com/tvolodi/ai-bpms-shared/common/middleware"
	dbutil "github.com/tvolodi/ai-bpms-shared/database"
)

func main() {
	// Load configuration
	cfg, err := config.Load("./configs")
	if err != nil {
		log.Fatalf("Failed to load configuration: %v\n", err)
	}

	// Setup logger
	logger := setupLogger(cfg)
	logger.Info("Starting HR Service...")

	// Connect to database
	db, err := connectDatabase(cfg, logger)
	if err != nil {
		logger.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migrations
	if err := migration.MigrateHRModels(db); err != nil {
		logger.Fatalf("Failed to run migrations: %v", err)
	}

	// Seed default data
	if err := migration.SeedLeaveTypes(db); err != nil {
		logger.Warnf("Failed to seed leave types: %v", err)
	}

	// Initialize repositories
	employeeRepo := repositories.NewEmployeeRepository(db)
	departmentRepo := repositories.NewDepartmentRepository(db)
	leaveRepo := repositories.NewLeaveRepository(db)
	salaryRepo := repositories.NewSalaryRepository(db)

	// Initialize services
	employeeService := services.NewEmployeeService(employeeRepo, departmentRepo)
	leaveService := services.NewLeaveService(leaveRepo, employeeRepo)
	salaryService := services.NewSalaryService(salaryRepo, employeeRepo)

	// Setup Gin router
	engine := gin.Default()

	// Apply middleware
	engine.Use(middleware.RequestLogger())

	// Health check endpoint
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy", "service": "hr-service"})
	})

	// Initialize handlers and register routes
	apiGroup := engine.Group("/api/v1/hr")
	{
		employeeHandler := handlers.NewEmployeeHandler(employeeService, logger)
		employeeHandler.RegisterRoutes(apiGroup)

		leaveHandler := handlers.NewLeaveHandler(leaveService, logger)
		leaveHandler.RegisterRoutes(apiGroup)

		salaryHandler := handlers.NewSalaryHandler(salaryService, logger)
		salaryHandler.RegisterRoutes(apiGroup)
	}

	// Start server
	port := cfg.Server.Port
	host := cfg.Server.Host
	addr := fmt.Sprintf("%s:%d", host, port)

	logger.Infof("HR Service listening on %s", addr)

	// Graceful shutdown
	go func() {
		sigint := make(chan os.Signal, 1)
		signal.Notify(sigint, os.Interrupt, syscall.SIGTERM)
		<-sigint

		logger.Info("Shutdown signal received, gracefully shutting down...")
		os.Exit(0)
	}()

	if err := engine.Run(addr); err != nil {
		logger.Fatalf("Failed to start server: %v", err)
	}
}

// setupLogger initializes the logrus logger
func setupLogger(cfg *config.Config) *logrus.Logger {
	logger := logrus.New()

	// Set log level
	switch cfg.Logging.Level {
	case "debug":
		logger.SetLevel(logrus.DebugLevel)
	case "info":
		logger.SetLevel(logrus.InfoLevel)
	case "warn":
		logger.SetLevel(logrus.WarnLevel)
	case "error":
		logger.SetLevel(logrus.ErrorLevel)
	default:
		logger.SetLevel(logrus.InfoLevel)
	}

	// Set output format
	if cfg.Logging.Format == "json" {
		logger.SetFormatter(&logrus.JSONFormatter{})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
		})
	}

	logger.SetOutput(os.Stdout)
	return logger
}

// connectDatabase establishes a database connection
func connectDatabase(cfg *config.Config, logger *logrus.Logger) (*gorm.DB, error) {
	// Convert config to shared config format
	sharedConfig := &commonconfig.Config{
		Database: commonconfig.DatabaseConfig{
			Host:         cfg.Database.Host,
			Port:         cfg.Database.Port,
			User:         cfg.Database.User,
			Password:     cfg.Database.Password,
			DBName:       cfg.Database.DBName,
			SSLMode:      cfg.Database.SSLMode,
			MaxOpenConns: cfg.Database.MaxConnections,
			MaxIdleConns: 5,
			MaxLifetime:  0,
		},
		Logging: commonconfig.LoggingConfig{
			Level: cfg.Logging.Level,
		},
	}

	db, err := dbutil.Connect(sharedConfig)
	if err != nil {
		return nil, err
	}

	logger.Info("Successfully connected to database")
	return db, nil
}
