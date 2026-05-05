package queue

import (
	"log"
	"time"
	"github.com/ShivamYadav0/GoGateway/internal/models"
	"gorm.io/gorm"
)

type OutboxRelay struct {
	DB    *gorm.DB
	Kafka *KafkaProducer
}

func (r *OutboxRelay) StartRelay() {
	ticker := time.NewTicker(2 * time.Second) // Poll every 2 seconds
	for range ticker.C {
		var events []models.Outbox
		// Find unprocessed events
		r.DB.Where("processed = ?", false).Limit(10).Find(&events)

		for _, event := range events {
			// Push to Kafka
			err := r.Kafka.SendEvent(event.Topic, event.Payload)
			if err == nil {
				// Mark as processed upon success
				r.DB.Model(&event).Update("processed", true)
				log.Printf("[Relay] Successfully pushed event ID %d to Kafka", event.ID)
			} else {
				log.Printf("[Relay] Failed to push event ID %d: %v", event.ID, err)
			}
		}
	}
}