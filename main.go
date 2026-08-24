package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/francis-perbs/auth-system-go/auth"
	"github.com/francis-perbs/auth-system-go/db"
	"github.com/francis-perbs/auth-system-go/handlers"
	"github.com/francis-perbs/auth-system-go/middleware"
	"github.com/francis-perbs/auth-system-go/models"
	"github.com/francis-perbs/auth-system-go/services"
	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

// loadEnv loads environment variables from .env file
func loadEnv() {
	// load .env file if exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Check required variables
	requiredVars := []string{
		"DATABASE_URL", "JWT_SECRET", "ACCESS_TOKEN_TTL", "REDIS_ADDR", "REDIS_PASSWORD",
	}
	for _, v := range requiredVars {
		if os.Getenv(v) == "" {
			log.Fatalf("Required env variable %s is not set.", v)
		}
	}
}

func main() {
	// Load env variables
	loadEnv()

	// Connect to the postgres database
	database, err := db.Connect(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Connect to the redis server
	//rdb, err := db.RedisConnect(os.Getenv("REDIS_ADDR"), os.Getenv("REDIS_PASSWORD"))
	rdb, err := db.RedisConnect(os.Getenv("REDIS_ADDR"), os.Getenv("REDIS_PASSWORD"), os.Getenv("REDIS_HOST"), os.Getenv("CERT_FILE"))
	if err != nil {
		log.Fatalf("Failed to connect to redis: %v", err)
	}

	r := mux.NewRouter()

	// Create repositories
	userRepo := models.NewUserRepository(database)
	refreshTokenRepo := models.NewRefreshTokenRepository(database)

	// Get access token ttl from env variable
	accessTokenTTLStr := os.Getenv("ACCESS_TOKEN_TTL")
	if accessTokenTTLStr == "" {
		accessTokenTTLStr = "60" // default fallback (i.e. 60 minutes)
	}

	// Parse string to time.Duration
	accessTokenTTL, err := strconv.Atoi(accessTokenTTLStr)
	if err != nil {
		log.Fatalf("Invalid access token ttl format: %v", err)
	}

	// Get shorten URL
	shortenURL := os.Getenv("BASE_URL")
	if shortenURL == "" {
		shortenURL = "http://localhost:8080/s"
	}

	// Get code length
	codeLengthStr := os.Getenv("CODE_LENGTH")
	if codeLengthStr == "" {
		codeLengthStr = "7"
	}
	codeLength, err := strconv.Atoi(codeLengthStr)
	if err != nil {
		log.Fatalf("Invalid code length: %v", err)
	}

	// Create services
	authService := auth.NewAuthService(userRepo, refreshTokenRepo, os.Getenv("JWT_SECRET"), time.Duration(accessTokenTTL)*time.Minute)
	shortenService := services.NewShortener(rdb, shortenURL, codeLength)

	// Create handlers
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userRepo)
	shortenHandler := handlers.NewShortenHandler(shortenService)

	// Public routes
	publicURL := r.PathPrefix("/s").Subrouter()
	publicURL.HandleFunc("/api/auth/register", authHandler.Register).Methods("POST")
	publicURL.HandleFunc("/api/auth/login", authHandler.Login).Methods("POST")
	publicURL.HandleFunc("/api/auth/refresh", authHandler.RefreshToken).Methods("POST")
	publicURL.HandleFunc("/{code}", shortenHandler.HandleRedirect).Methods("GET")

	// Protected routes
	protectedURL := r.PathPrefix("/w").Subrouter()
	protectedURL.Use(middleware.AuthMiddleware(authService))
	protectedURL.HandleFunc("/profile", userHandler.Profile).Methods("GET")
	protectedURL.HandleFunc("/shorten", shortenHandler.HandleShorten).Methods("POST")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, middleware.CORSMiddleware(r)))
}
