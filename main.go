package main

import (
	"Mohassan521/rate-limiting-gateway/config"
	"Mohassan521/rate-limiting-gateway/internal/handler"
	"Mohassan521/rate-limiting-gateway/internal/limiter"
	"Mohassan521/rate-limiting-gateway/internal/middleware"
	"Mohassan521/rate-limiting-gateway/internal/storage"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg := config.MustLoad()

	redis, err := storage.NewRedisClient(cfg.RedisAddr, cfg.RedisPass, cfg.RedisDB)
	if err != nil {
		log.Fatal("Failed to connect to Redis:", err)
	}
	defer redis.Close()
	log.Println("✅ Connected to Redis")


	// Initialize components
	ruleStore := storage.NewRuleStore(redis.GetClient())
	tokenBucket := limiter.NewTokenBucket(redis.GetClient())
	slidingWindow := limiter.NewSlidingWindow(redis.GetClient())


	// Create handlers
	adminHandler := handler.NewAdminHandler(ruleStore)
	rateLimitMiddleware := middleware.NewRateLimitMiddleware(ruleStore, tokenBucket, slidingWindow)

	// Setup routes
	mux := http.NewServeMux()

	// Admin routes (configure rules)
	mux.HandleFunc("POST /admin/rules", adminHandler.CreateRule)
	mux.HandleFunc("GET /admin/rules", adminHandler.GetRules)
	mux.HandleFunc("GET /admin/rules/{route}", adminHandler.GetRule)
	mux.HandleFunc("DELETE /admin/rules/{route}", adminHandler.DeleteRule)
	mux.HandleFunc("PATCH /admin/rules/{route}/toggle", adminHandler.ToggleRule)


	// Test endpoints (to demonstrate rate limiting)
	mux.HandleFunc("GET /api/test", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"message":"Hello! Rate limiting is working!"}`))
	})

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"healthy"}`))
	})

	// Apply middleware
	handler := middleware.Logger(rateLimitMiddleware.RateLimit(mux))

	// Create server
	server := &http.Server{
		Addr:    cfg.HTTPAddress,
		Handler: handler,
	}


	// Graceful shutdown
	go func() {
		log.Printf("🚀 Server starting on %s\n", cfg.HTTPAddress)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server error:", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("✅ Server stopped gracefully")
}