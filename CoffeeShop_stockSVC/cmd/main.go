package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	cacheImpl "github.com/coffeeshop/stock-service/internal/cache/implementation"
	"github.com/coffeeshop/stock-service/internal/config"
	"github.com/coffeeshop/stock-service/internal/handler"
	"github.com/coffeeshop/stock-service/internal/messaging/consumer"
	"github.com/coffeeshop/stock-service/internal/messaging/publisher"
	repoImpl "github.com/coffeeshop/stock-service/internal/repository/implementation"
	service "github.com/coffeeshop/stock-service/internal/service/implementation"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
)

/*
	Go uses context to carry deadlines, cancellation signals, and request-scoped values across function calls. context.Background() is the root context.
	It's like a top-level container that passes down to every DB call, Redis call, and AMQP call so they can be cancelled if needed.
	I's like a bag with cancellation and timeout info that we pass around. If the HTTP request is cancelled (e.g. client disconnects), the context gets cancelled and all DB/Redis/AMQP calls using that context will stop immediately, preventing resource leaks and unnecessary work.
	It also has information about the request, so you can store things like user ID or request ID in the context and access it in your service and repository layers without changing function signatures everywhere.
*/

func main() {

	// -------------------------------------------------------------------------
	// 1. Load config from .env / environment variables
	// -------------------------------------------------------------------------
	cfg := config.Load()

	// -------------------------------------------------------------------------
	// 2. Connect to PostgreSQL
	// pgxpool creates a connection pool — reuses connections instead of
	// opening a new one for every query (same concept as Hikari in Spring Boot)
	// -------------------------------------------------------------------------
	ctx := context.Background()
	pgPool, err := pgxpool.New(ctx, cfg.Postgres.DSN())
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	defer pgPool.Close()

	// Ping to verify the connection is actually working
	if err := pgPool.Ping(ctx); err != nil {
		log.Fatalf("PostgreSQL ping failed: %v", err)
	}
	log.Println("Connected to PostgreSQL")

	// -------------------------------------------------------------------------
	// 3. Connect to Redis
	// -------------------------------------------------------------------------
	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr(),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	// Ping Redis to verify connection
	if _, err := redisClient.Ping(ctx).Result(); err != nil {
		log.Fatalf("Redis ping failed: %v", err)
	}
	log.Println("Connected to Redis")
	defer redisClient.Close()

	// -------------------------------------------------------------------------
	// 4. Connect to RabbitMQ
	// -------------------------------------------------------------------------
	amqpConn, err := amqp.Dial(cfg.RabbitMQ.URL())
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer amqpConn.Close()
	log.Println("Connected to RabbitMQ")

	// Open a channel — in RabbitMQ a channel is a virtual connection inside
	// the main connection. You publish and consume messages through channels,
	// not directly through the connection.
	amqpChannel, err := amqpConn.Channel()
	if err != nil {
		log.Fatalf("Failed to open RabbitMQ channel: %v", err)
	}
	defer amqpChannel.Close()

	// -------------------------------------------------------------------------
	// 5. Wire up dependencies
	// This is manual dependency injection — Go has no Spring IoC container,
	// so we create and connect everything ourselves in main.go
	// -------------------------------------------------------------------------

	// Repositories — talk to PostgreSQL
	ingredientRepo := repoImpl.NewIngredientRepository(pgPool)
	stockRepo := repoImpl.NewStockRepository(pgPool)

	// Cache — talks to Redis
	stockCache := cacheImpl.NewStockCache(redisClient)

	// Publisher — publishes stock.low to RabbitMQ
	eventPublisher := publisher.NewEventPublisher(amqpChannel, cfg.RabbitMQ)

	// Service — business logic, depends on repos, cache and publisher
	stockService := service.NewStockService(stockRepo, ingredientRepo, stockCache, eventPublisher)

	// Handlers — HTTP layer, depends on service
	stockHandler := handler.NewStockHandler(stockService)
	ingredientHandler := handler.NewIngredientHandler(stockService)

	// Consumers — AMQP listeners, depend on service
	saleConsumer := consumer.NewSaleConsumer(amqpChannel, cfg.RabbitMQ, stockService)
	restockConsumer := consumer.NewRestockConsumer(amqpChannel, cfg.RabbitMQ, stockService)

	// -------------------------------------------------------------------------
	// 6. Start AMQP consumers in goroutines
	// A goroutine is Go's lightweight thread — like a Java thread but much
	// cheaper. We run consumers in the background so they don't block the
	// HTTP server from starting.
	// -------------------------------------------------------------------------
	go func() {
		if err := saleConsumer.Start(ctx); err != nil {
			log.Printf("Sale consumer error: %v", err)
		}
	}()

	go func() {
		if err := restockConsumer.Start(ctx); err != nil {
			log.Printf("Restock consumer error: %v", err)
		}
	}()

	log.Println("AMQP consumers started")

	// -------------------------------------------------------------------------
	// 7. Set up Gin router and routes
	// -------------------------------------------------------------------------
	router := gin.Default() // Default includes Logger and Recovery middleware

	///CORS middleware — allow requests from frontend (e.g. http://localhost:4200)
	router.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "http://localhost:4200")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Health check — useful for Docker/Kubernetes to verify the service is alive
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "stock-service"})
	})

	// API routes

	stock := router.Group("/stock")
	{
		stock.GET("", stockHandler.FindAll)      // GET /stock
		stock.GET("/:id", stockHandler.FindById) // GET /stock/:id
	}

	ingredients := router.Group("/ingredients")
	{
		ingredients.GET("", ingredientHandler.FindAll)      // GET /ingredients
		ingredients.GET("/:id", ingredientHandler.FindById) // GET /ingredients/:id
		ingredients.POST("", ingredientHandler.Create)      // POST /ingredients
		ingredients.PUT("/:id", ingredientHandler.Update)   // PUT /ingredients/:id
	}

	// -------------------------------------------------------------------------
	// 8. Graceful shutdown
	// When the process receives SIGINT (Ctrl+C) or SIGTERM (Docker stop),
	// we want to finish in-flight requests before shutting down —
	// not just kill the process abruptly.
	// -------------------------------------------------------------------------
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Start HTTP server in a goroutine so it doesn't block the shutdown logic
	go func() {
		addr := ":" + cfg.Server.Port
		log.Printf("Stock Service starting on port %s", cfg.Server.Port)
		if err := router.Run(addr); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Block here until we receive a shutdown signal
	<-quit
	log.Println("Shutting down Stock Service...")
	// Deferred closes (pgPool, redisClient, amqpConn) run automatically here
}
