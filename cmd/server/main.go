package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"ruleshub/internal/api"
	"ruleshub/internal/api/handler"
	"ruleshub/internal/config"
	"ruleshub/internal/engine"
	"ruleshub/internal/initializer"
	"ruleshub/internal/repository"
	"ruleshub/internal/service"
	"ruleshub/pkg/logger"
)

// @title RulesHub API
// @version 1.0
// @description API for RulesHub vulnerability management system.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8081
// @BasePath /api/v1
// @schemes http

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	initFlag := flag.Bool("init", false, "Initialize database from default resources directory")
	pocPath := flag.String("pp", "", "Path to POC directory")
	fpPath := flag.String("fp", "", "Path to Fingerprint directory")
	dictPath := flag.String("dp", "", "Path to Dictionary directory")
	source := flag.String("source", "", "Source of the POCs (e.g. 'custom', 'community')")
	flag.Parse()

	// Initialize Logger
	logger.InitLogger()

	// Load Configuration
	cfg, err := config.LoadConfig("config/config.yaml")
	if err != nil {
		slog.Error("Failed to load config", slog.String("error", err.Error()))
		// Fatal replacement
		panic(err)
	}

	// Connect to Database
	db, err := repository.NewMongoDB(cfg.MongoDB)
	if err != nil {
		slog.Error("Failed to connect to MongoDB", slog.String("error", err.Error()))
		panic(err)
	}
	defer func() {
		if err := db.Disconnect(nil); err != nil {
			slog.Error("Error disconnecting from MongoDB", slog.String("error", err.Error()))
		}
	}()
	slog.Info("Connected to MongoDB")

	// Repositories
	pocRepo := repository.NewPOCRepository(db)
	pocCategoryRepo := repository.NewPOCCategoryRepository(db)
	pocShareRepo := repository.NewPOCShareRepository(db)
	fingerprintRepo := repository.NewFingerprintRepository(db)
	dictRepo := repository.NewDictionaryRepository(db)
	dictCategoryRepo := repository.NewDictionaryCategoryRepository(db)
	taskRepo := repository.NewTaskRepository(db)

	// Ensure indexes (explicit; avoid hidden goroutine side effects)
	idxCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := pocRepo.EnsureIndexes(idxCtx); err != nil {
		slog.Error("Failed to ensure POC indexes", slog.String("error", err.Error()))
	}
	if err := pocCategoryRepo.EnsureIndexes(idxCtx); err != nil {
		slog.Error("Failed to ensure POC category indexes", slog.String("error", err.Error()))
	}
	if err := pocShareRepo.EnsureIndexes(idxCtx); err != nil {
		slog.Error("Failed to ensure POC share indexes", slog.String("error", err.Error()))
	}
	if err := fingerprintRepo.EnsureIndexes(idxCtx); err != nil {
		slog.Error("Failed to ensure Fingerprint indexes", slog.String("error", err.Error()))
	}
	if err := dictCategoryRepo.EnsureIndexes(idxCtx); err != nil {
		slog.Error("Failed to ensure Dictionary category indexes", slog.String("error", err.Error()))
	}
	if err := taskRepo.EnsureIndexes(idxCtx); err != nil {
		slog.Error("Failed to ensure Task indexes", slog.String("error", err.Error()))
	}

	// Dependencies
	pocRunner := engine.NewPOCRunner()
	pocService := service.NewPOCService(pocRepo, pocCategoryRepo, pocShareRepo, pocRunner)
	pocHandler := handler.NewPOCHandler(pocService)

	veoRunner := engine.NewVeoRunner()
	fingerprintService := service.NewFingerprintService(fingerprintRepo, veoRunner)
	fingerprintHandler := handler.NewFingerprintHandler(fingerprintService)

	dictService := service.NewDictionaryService(dictRepo, dictCategoryRepo)
	dictHandler := handler.NewDictionaryHandler(dictService)

	dashboardService := service.NewDashboardService(pocRepo, fingerprintRepo, dictRepo)
	dashboardHandler := handler.NewDashboardHandler(dashboardService)

	taskService := service.NewTaskService(cfg.Redis, taskRepo, pocService, fingerprintService)
	taskService.Start()
	defer func() {
		stopCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := taskService.Stop(stopCtx); err != nil {
			slog.Warn("Failed to stop task service cleanly", slog.String("error", err.Error()))
		}
	}()
	taskHandler := handler.NewTaskHandler(taskService)

	authService := service.NewAuthService(cfg.Auth)
	authHandler := handler.NewAuthHandler(authService)

	importHandler := handler.NewImportHandler(pocService, fingerprintService, dictService)

	// Check if initialization is requested
	if *initFlag || *pocPath != "" || *fpPath != "" || *dictPath != "" {
		slog.Info("Starting initialization...")
		init := initializer.NewInitializer(pocService, fingerprintService, dictService)

		var pDir, fDir, dDir string

		// If init flag is set, set default paths
		if *initFlag {
			pDir = "resources/Template"
			fDir = "resources/fingerprint"
			dDir = "resources/dict"
		}

		// Override with custom paths if provided
		if *pocPath != "" {
			pDir = *pocPath
		}
		if *fpPath != "" {
			fDir = *fpPath
		}
		if *dictPath != "" {
			dDir = *dictPath
		}

		if err := init.Run(pDir, fDir, dDir, *source); err != nil {
			slog.Error("Initialization failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
		slog.Info("Initialization completed successfully")
		os.Exit(0)
	}

	// Setup Router
	r := api.SetupRouter(cfg.Auth, pocHandler, fingerprintHandler, dictHandler, dashboardHandler, taskHandler, authHandler, importHandler)

	// Start Server
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	slog.Info("Starting server", slog.String("addr", addr))
	if err := r.Run(addr); err != nil {
		slog.Error("Failed to run server", slog.String("error", err.Error()))
		panic(err)
	}
}
