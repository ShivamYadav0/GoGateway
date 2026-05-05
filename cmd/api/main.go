package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"github.com/joho/godotenv"

	"github.com/ShivamYadav0/GoGateway/internal/auth"
	"github.com/ShivamYadav0/GoGateway/internal/handlers"
	"github.com/ShivamYadav0/GoGateway/internal/models"
	"github.com/ShivamYadav0/GoGateway/internal/repository"
	"github.com/ShivamYadav0/GoGateway/internal/queue"
 	"github.com/ShivamYadav0/GoGateway/internal/cache"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres" // sqlite --- IGNORE ---
	"gorm.io/gorm"
	"github.com/redis/go-redis/v9"
	"fmt"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment")
	}
	

	// Database
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=user password=password dbname=gin_db port=5432 sslmode=disable"
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	// db, _ := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	db.AutoMigrate(&models.User{}, &models.Product{}, &models.Outbox{})

	// Redis
	redisAddr := os.Getenv("REDIS_URL")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	rdb := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	userRepo := &repository.UserRepository{DB: db}
	authHandler := &handlers.AuthHandler{Repo: userRepo}

	r := gin.Default()
	r.POST("/register", authHandler.Register)
	r.POST("/login", authHandler.Login)

	api := r.Group("/api/v1")
	api.Use(auth.AuthMiddleware())
	{
		api.GET("/profile", handlers.GetProfile)
	}

	// Kafka
	brokers := []string{os.Getenv("KAFKA_BROKERS")}
	if len(brokers) == 0 || brokers[0] == "" {
		brokers = []string{"localhost:9092"}
	}
	producer := queue.NewKafkaProducer(brokers)
	kProducer := &queue.KafkaProducer{Producer: producer}

	consumerClient := queue.NewKafkaConsumer(brokers)
	kConsumer := &queue.KafkaConsumer{Consumer: consumerClient}

	// Start Kafka Consumer in the background
	go kConsumer.ConsumeEvents("product_created")

	// Start Outbox Relay
	relay := &queue.OutboxRelay{DB: db, Kafka: kProducer}
	go relay.StartRelay()
	fmt.Println("[*] Outbox Relay started...")


	// Inject into Handler
	productCache := &cache.ProductCache{Client: rdb}
	productHandler := &handlers.ProductHandler{
		DB:    db,
		Cache: productCache,
		Kafka: kProducer,
	}

	{
		api.POST("/products", productHandler.CreateProduct)
		api.GET("/products/:id", productHandler.GetProduct)
	}



	///-----

	srv := &http.Server{Addr: port, Handler: r}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}