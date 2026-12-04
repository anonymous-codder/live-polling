package main

import (
	"context"
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"

	"polling/internal/config"
	"polling/internal/handlers"
	"polling/internal/middleware"
	"polling/internal/services"
	"polling/internal/store"
)

func main() {
	cfg := config.Load()

	mongoClient, err := store.NewMongo(cfg.MongoURI)
	if err != nil {
		log.Fatal("mongo: ", err)
	}
	rdb, err := store.NewRedis(cfg.RedisURL)
	if err != nil {
		log.Fatal("redis: ", err)
	}

	db := mongoClient.Database("polling")

	authSvc := services.NewAuthService(db, cfg.JWTSecret)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	if err := authSvc.EnsureIndexes(ctx); err != nil {
		log.Fatal("indexes: ", err)
	}
	cancel()

	authHandler := handlers.NewAuthHandler(authSvc)

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{cfg.ClientOrigin},
		AllowMethods: []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:       12 * time.Hour,
	}))

	r.GET("/health", func(c *gin.Context) {
		ctx := c.Request.Context()
		if err := mongoClient.Ping(ctx, nil); err != nil {
			c.JSON(503, gin.H{"status": "mongo down"})
			return
		}
		if err := rdb.Ping(ctx).Err(); err != nil {
			c.JSON(503, gin.H{"status": "redis down"})
			return
		}
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	api.POST("/auth/signup", authHandler.Signup)
	api.POST("/auth/login", authHandler.Login)
	api.GET("/auth/me", middleware.RequireAuth(authSvc), authHandler.Me)

	log.Println("server listening on :" + cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}