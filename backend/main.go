package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"livepoll/internal/handlers"
	"livepoll/internal/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func main() {
	port := envOr("PORT", "8080")
	mongoURI := envOr("MONGO_URI", "mongodb://localhost:27017")
	mongoDBName := envOr("MONGO_DB", "livepoll")
	redisURL := envOr("REDIS_URL", "redis://localhost:6379")
	jwtSecret := envOr("JWT_SECRET", "dev-secret-change-in-prod")
	corsOrigin := envOr("CORS_ORIGIN", "http://localhost:5173")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	mongoClient, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatalf("mongodb connect error: %v", err)
	}
	if err := mongoClient.Ping(ctx, nil); err != nil {
		log.Fatalf("mongodb ping error: %v", err)
	}
	defer func() { _ = mongoClient.Disconnect(context.Background()) }()
	db := mongoClient.Database(mongoDBName)

	redisOpts, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatalf("redis url parse error: %v", err)
	}
	rdb := redis.NewClient(redisOpts)
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis ping error: %v", err)
	}
	defer func() { _ = rdb.Close() }()

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins:     strings.Split(corsOrigin, ","),
		AllowMethods:     []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	authHandler := handlers.NewAuthHandler(db, jwtSecret)
	pollHandler := handlers.NewPollHandler(db, rdb)

	api := r.Group("/api")
	{
		api.POST("/auth/signup", authHandler.Signup)
		api.POST("/auth/login", authHandler.Login)

		// Public poll viewing, voting, and live SSE stream
		api.GET("/polls/:id", pollHandler.GetPoll)
		api.POST("/polls/:id/vote", pollHandler.Vote)
		api.GET("/polls/:id/stream", pollHandler.StreamResults)

		// Protected routes for poll creators
		protected := api.Group("")
		protected.Use(middleware.AuthRequired(jwtSecret))
		{
			protected.GET("/auth/me", authHandler.Me)
			protected.GET("/polls", pollHandler.ListMyPolls)
			protected.POST("/polls", pollHandler.CreatePoll)
			protected.PATCH("/polls/:id/toggle", pollHandler.TogglePoll)
			protected.DELETE("/polls/:id", pollHandler.DeletePoll)
		}
	}

	log.Printf("LivePoll backend listening on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
