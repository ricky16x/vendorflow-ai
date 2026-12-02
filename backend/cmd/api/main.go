package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vendorflow-ai/backend/internal/ai"
	"github.com/vendorflow-ai/backend/internal/config"
	"github.com/vendorflow-ai/backend/internal/handlers"
	"github.com/vendorflow-ai/backend/internal/repository"
	"github.com/vendorflow-ai/backend/internal/storage"
	"github.com/vendorflow-ai/backend/internal/workflow"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg := config.Load()
	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	var pool *pgxpool.Pool
	if cfg.DatabaseURL != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		p, err := pgxpool.New(ctx, cfg.DatabaseURL)
		cancel()
		if err != nil {
			logger.Error("failed to initialize database pool", "error", err)
		} else if err := p.Ping(context.Background()); err != nil {
			logger.Error("database ping failed", "error", err)
			p.Close()
		} else {
			pool = p
			logger.Info("connected to PostgreSQL database")
		}
	} else {
		logger.Warn("DATABASE_URL is not configured; DB-backed endpoints will return 503 until configured")
	}
	if pool != nil {
		defer pool.Close()
	}

	store := repository.NewPostgresStore(pool)

	var docStorage storage.DocumentStorage
	if cfg.SupabaseURL != "" && cfg.SupabaseServiceRoleKey != "" {
		docStorage = storage.NewSupabaseStorage(cfg.SupabaseURL, cfg.SupabaseServiceRoleKey, cfg.SupabaseStorageBucket)
		logger.Info("using Supabase Storage for private PDFs", "bucket", cfg.SupabaseStorageBucket)
	} else {
		docStorage = storage.NewLocalStorage(cfg.LocalStorageDir)
		logger.Info("using local disk fallback for PDFs", "dir", cfg.LocalStorageDir)
	}

	extractor := ai.NewGeminiExtractor(cfg.GeminiAPIKey, cfg.GeminiModel, store)
	orchestrator := workflow.NewOrchestrator(store, docStorage, extractor)
	h := handlers.NewHandler(store, docStorage, orchestrator, cfg.MaxUploadBytes)

	router := NewRouter(cfg, h)

	srv := &http.Server{
		Addr:              "0.0.0.0:" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info("starting VendorFlow AI backend", "port", cfg.Port, "env", cfg.AppEnv)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("forced shutdown", "error", err)
	}
}

// NewRouter builds the Gin router with CORS, request size limits, and all API routes.
func NewRouter(cfg *config.Config, h *handlers.Handler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.AllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	// Limit multipart memory and JSON body size
	r.MaxMultipartMemory = cfg.MaxUploadBytes + (1 << 20)

	r.GET("/health", h.Health)

	v1 := r.Group("/api/v1")
	{
		v1.GET("/health", h.Health)
		v1.POST("/documents/upload", h.UploadDocument)
		v1.POST("/vendors", h.CreateVendor)
		v1.GET("/vendors", h.ListVendors)
		v1.GET("/dashboard/metrics", h.GetDashboardMetrics)
		v1.GET("/runs/:id", h.GetRunDetail)
	}

	return r
}
