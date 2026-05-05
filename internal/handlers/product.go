package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"github.com/ShivamYadav0/GoGateway/internal/cache"
	"github.com/ShivamYadav0/GoGateway/internal/models"
	"github.com/ShivamYadav0/GoGateway/internal/queue"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ProductHandler struct {
	DB    *gorm.DB
	Cache *cache.ProductCache
	Kafka *queue.KafkaProducer
}


func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var p models.Product
	if err := c.ShouldBindJSON(&p); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	// EXECUTE ATOMIC TRANSACTION
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		// 1. Save the Product
		if err := tx.Create(&p).Error; err != nil {
			return err
		}

		// 2. Save the Event to the Outbox (Payload is the product data)
		payload, _ := json.Marshal(p)
		event := models.Outbox{
			Topic:   "product_created",
			Payload: string(payload),
		}
		if err := tx.Create(&event).Error; err != nil {
			return err
		}

		return nil // Transaction commits here
	})

	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to process product creation"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Product saved and event queued", "data": p})
}
func (h *ProductHandler) GetProduct(c *gin.Context) {
	id := c.Param("id")

	// 1. Try Cache First
	p, err := h.Cache.GetProduct(c.Request.Context(), id)
	if err == nil {
		c.JSON(http.StatusOK, gin.H{"data": p, "source": "cache"})
		return
	}

	// 2. If not in cache, get from DB
	var dbProd models.Product
	if err := h.DB.First(&dbProd, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	// 3. Update Cache for next time
	if err := h.Cache.SetProduct(c.Request.Context(), id, dbProd); err != nil {
		// Log error but don't fail
		log.Printf("Failed to cache product: %v", err)
	}

	c.JSON(http.StatusOK, gin.H{"data": dbProd, "source": "database"})
}
