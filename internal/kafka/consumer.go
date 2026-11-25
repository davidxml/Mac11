package kafka

import (
	"/models"
	"context"
	"encoding/json"
	"log"

	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader *kafka.Reader 
}

func NewConsumer(brokerAddr, topic, groupID string) *Consumer {
	r := kafka.NewReader(kafka.ReaderConfig {
		Brokers:	[]string{brokerAddr},
		Topic:		topic,
		GroupID: 	groupID,
		MinBytes: 	10e3,
		MaxBytes:	10e6,
	})

	log.Printf("Kafka consumer initialised for topic: %s (group: %s)", topic, groupID)
	return &Consumer{reader: r}

}

func (c *Consumer) StartListening(ctx context.Context, handler func(ctx context.Context, event models.SubscriptionEvent) error) {
	for{
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				log.Println("Kafka consumer shutting down....")
				return
			}
			log.Printf("Error reading Kafka message: %v", err)
			continue
		}

		var event models.SubscriptionEvent
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			log.Printf("Failed to decode Kafka event JSON: %v", err)
			continue
		}

		if err := handler(ctx, event); err != nil {
			log.Printf("Error processing event for subscription %s: %v", event.SubscriptionID, err)
		}
	}
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}