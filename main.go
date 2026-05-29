package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"google.golang.org/genai"
	"service-plailist/internal/handlers"
)

func main() {
	_ = godotenv.Load()
	_ = godotenv.Load("../fe/.env")
	_ = godotenv.Load("fe/.env")

	gin.SetMode(gin.DebugMode)

	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		apiKey = os.Getenv("GOOGLE_API_KEY")
	}

	var client *genai.Client
	ctx := context.Background()
	if apiKey != "" && apiKey != "MY_GEMINI_API_KEY" {
		var err error
		client, err = genai.NewClient(ctx, &genai.ClientConfig{APIKey: apiKey})
		if err != nil {
			log.Printf("Gagal inisialisasi Gemini Client: %v", err)
		} else {
			log.Println("Gemini AI successfully initialized server-side in Go.")
		}
	} else {
		log.Println("WARNING: GEMINI_API_KEY/GOOGLE_API_KEY is not configured or has placeholder value. A backup mock-curation engine will be utilized.")
	}

	h := handlers.New(client, apiKey)
	r := gin.Default()
	r.Use(corsMiddleware())

	r.POST("/api/user/music-profile", h.MusicProfile)
	r.POST("/api/curate/generate", h.Generate)
	r.POST("/api/curate/extend", h.Extend)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("PLAI-LIST server (Go/Gin) is running at http://localhost:%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
