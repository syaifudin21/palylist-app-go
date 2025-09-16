package main

import (
	"context"
	"log"
	"net/http"

	"github.com/labstack/echo/v4"
	"youtube-app/internal/auth"
	"youtube-app/internal/config"
	"youtube-app/internal/database"
	"youtube-app/internal/handlers"
	"youtube-app/internal/store"
)

// placeholder handler for Echo
func notImplementedHandler(c echo.Context) error {
	return c.JSON(http.StatusNotImplemented, map[string]string{"message": "Endpoint not yet implemented."})
}

func main() {
	// Load configuration from .env file
	cfg := config.LoadConfig()

	// Run database migrations
	database.RunMigrations(cfg.DatabaseURL)

	// Connect to the database
	dbPool := database.ConnectDB(cfg.DatabaseURL)
	defer dbPool.Close()

	// Ping the database to ensure connectivity
	if err := dbPool.Ping(context.Background()); err != nil {
		log.Fatalf("Could not ping database: %v", err)
	}

	// --- Setup Dependencies ---
	googleOAuthConfig := auth.SetupGoogleOAuthConfig(cfg)
	userStore := store.NewUserStore(dbPool)
	authHandler := handlers.NewAuthHandler(googleOAuthConfig, userStore, cfg)

	// --- Echo Instance ---
	e := echo.New()

	// --- API Routes ---
	// Auth routes
	authGroup := e.Group("/auth")
	authGroup.GET("/google/login", authHandler.Login)
	authGroup.GET("/google/callback", authHandler.Callback)
	// The /me endpoint is protected by the JWT middleware
	authGroup.GET("/me", authHandler.Profile, auth.JWTMiddleware(cfg.JWTSecretKey))

	apiGroup := e.Group("/api")

	// Admin routes
	adminGroup := apiGroup.Group("/admin")
	adminGroup.POST("/playlists", notImplementedHandler)
	adminGroup.PUT("/playlists/:id", notImplementedHandler)
	adminGroup.DELETE("/playlists/:id", notImplementedHandler)
	adminGroup.POST("/playlists/:id/videos", notImplementedHandler)

	// Public/Member routes
	apiGroup.GET("/playlists", notImplementedHandler)
	apiGroup.GET("/playlists/:id", notImplementedHandler)

	// Payment routes
	apiGroup.POST("/playlists/:id/purchase", notImplementedHandler)
	e.POST("/api/webhooks/ipaymu", notImplementedHandler) // Webhook route is top-level under /api

	// Member content access routes
	meGroup := apiGroup.Group("/me")
	meGroup.GET("/playlists", notImplementedHandler)
	meGroup.GET("/playlists/:playlist_id/videos", notImplementedHandler)
	meGroup.POST("/videos/:video_id/request-access", notImplementedHandler)

	// Start server
	e.Logger.Fatal(e.Start(":8080"))
}
