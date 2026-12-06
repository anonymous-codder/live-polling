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
	"polling/internal/realtime"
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
	pollSvc := services.NewPollService(db)
	voteSvc := services.NewVoteService(db, pollSvc, rdb)
	pollSvc.OnDeleted = voteSvc.DeleteForPoll // deleting a poll also removes its votes and counter

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	if err := authSvc.EnsureIndexes(ctx); err != nil {
		log.Fatal("auth indexes: ", err)
	}
	if err := pollSvc.EnsureIndexes(ctx); err != nil {
		log.Fatal("poll indexes: ", err)
	}
	if err := voteSvc.EnsureIndexes(ctx); err != nil {
		log.Fatal("vote indexes: ", err)
	}
	cancel()

	// One Redis subscription for the whole server; it feeds every live connection.
	appCtx, stop := context.WithCancel(context.Background())
	defer stop()
	hub := realtime.NewHub(rdb)
	go hub.Run(appCtx)

	authHandler := handlers.NewAuthHandler(authSvc)
	pollHandler := handlers.NewPollHandler(pollSvc)
	voteHandler := handlers.NewVoteHandler(voteSvc)
	liveHandler := handlers.NewLiveHandler(pollSvc, voteSvc, hub)

	r := gin.Default()

	// How we learn a visitor's real IP (used by the rate limiter).
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		log.Fatal("trusted proxies: ", err)
	}
	if cfg.ClientIPHeader != "" {
		r.TrustedPlatform = cfg.ClientIPHeader
	}

	r.Use(middleware.SecureHeaders())
	r.Use(middleware.LimitBody(16 << 10)) // 16 KB is plenty for any request we accept
	r.Use(cors.New(cors.Config{
		AllowOrigins: cfg.ClientOrigins,
		AllowMethods: []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Authorization", "Content-Type", "X-Voter-ID"},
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

	// Strict for passwords, generous for votes (a whole classroom may share one IP).
	authLimit := middleware.RateLimit(rdb, "auth", 20, 10*time.Minute)
	voteLimit := middleware.RateLimit(rdb, "vote", 300, time.Minute)

	api := r.Group("/api")

	// Temporary helper to check how visitor IPs arrive on the host. Off unless DEBUG_IP=true.
	if cfg.DebugIP {
		log.Println("WARNING: DEBUG_IP is on. Turn it off after checking.")
		api.GET("/debug/ip", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"clientIP":       c.ClientIP(),
				"remoteAddr":     c.Request.RemoteAddr,
				"xForwardedFor":  c.GetHeader("X-Forwarded-For"),
				"cfConnectingIP": c.GetHeader("CF-Connecting-IP"),
				"trueClientIP":   c.GetHeader("True-Client-IP"),
			})
		})
	}

	// public routes
	api.POST("/auth/signup", authLimit, authHandler.Signup)
	api.POST("/auth/login", authLimit, authHandler.Login)
	api.GET("/polls/:id", pollHandler.Get)
	api.GET("/polls/:id/results", voteHandler.Results)
	api.GET("/polls/:id/live", liveHandler.Stream)
	api.POST("/polls/:id/vote", voteLimit, voteHandler.Vote)

	// routes that need a valid login token
	authed := api.Group("", middleware.RequireAuth(authSvc))
	authed.GET("/auth/me", authHandler.Me)
	authed.POST("/polls", pollHandler.Create)
	authed.GET("/my/polls", pollHandler.Mine)
	authed.PATCH("/polls/:id/close", pollHandler.Close)
	authed.DELETE("/polls/:id", pollHandler.Delete)

	log.Println("server listening on :" + cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}