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
	"github.com/ShivamYadav0/GoGateway/internal/cache"
	"github.com/ShivamYadav0/GoGateway/internal/handlers"
	"github.com/ShivamYadav0/GoGateway/internal/models"
	"github.com/ShivamYadav0/GoGateway/internal/queue"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=db user=user password=password dbname=gin_db port=5432 sslmode=disable"
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	db.AutoMigrate(&models.Product{}, &models.Outbox{})

	redisAddr := os.Getenv("REDIS_URL")
	if redisAddr == "" {
		redisAddr = "redis:6379"
	}

	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	brokers := []string{os.Getenv("KAFKA_BROKERS")}
	if len(brokers) == 0 || brokers[0] == "" {
		brokers = []string{"kafka:9092"}
	}

	producer := queue.NewKafkaProducer(brokers)
	kProducer := &queue.KafkaProducer{Producer: producer}

	relay := &queue.OutboxRelay{DB: db, Kafka: kProducer}
	go relay.StartRelay()
	log.Println("[*] Product outbox relay started")

	productCache := &cache.ProductCache{Client: rdb}
	productHandler := &handlers.ProductHandler{
		DB:    db,
		Cache: productCache,
		Kafka: kProducer,
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = ":8082"
	}

	r := gin.Default()
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "product ok"})
	})

	api := r.Group("/api/v1")
	api.Use(auth.AuthMiddleware())
	{
		api.POST("/products", productHandler.CreateProduct)
		api.GET("/products/:id", productHandler.GetProduct)
	}

	srv := &http.Server{Addr: port, Handler: r}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("product listen: %s", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}
