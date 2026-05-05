package queue

import (
	"fmt"
	"log"

	"github.com/IBM/sarama"
)

type KafkaConsumer struct {
	Consumer sarama.Consumer
}

func NewKafkaConsumer(brokers []string) sarama.Consumer {
	config := sarama.NewConfig()
	consumer, err := sarama.NewConsumer(brokers, config)
	if err != nil {
		log.Fatalf("Error creating Kafka consumer: %v", err)
	}
	return consumer
}

func (k *KafkaConsumer) ConsumeEvents(topic string) {
	partitionConsumer, err := k.Consumer.ConsumePartition(topic, 0, sarama.OffsetNewest)
	if err != nil {
		log.Printf("Failed to start consumer for partition: %v", err)
		return
	}
	defer partitionConsumer.Close()

	fmt.Printf("[*] Background Worker: Waiting for events on topic [%s]...\n", topic)

	for msg := range partitionConsumer.Messages() {
		// This is where you would trigger an email, update ElasticSearch, etc.
		log.Printf(" [x] KAFKA_WORKER: Processed background task for product: %s", string(msg.Value))
	}
}