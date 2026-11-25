package kafka

import (
	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
}

func NewProducer(brokerAddr, topic string) *Producer {
	w := &kafka.Writer {
		Addr:						kafka.TCP(brokerAddr),
		Topic:						topic,
		Balancer: 					&kafka.LeastBytes{},
		AllowAutoTopicCreation: 	true,
		WriteTimeout:				10 * time.Second
	}

	log.Printf("Kafka producer initialized for topic: %s", topic)
	return &Producer{writer: w}
}

func (p *Producer) PublishEvent(ctx context.Context, event models.SubscriptionEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	msg := kafka.Message{
		Key:	[]byte(event.SubscriptionID)
		Value:	payload,
	}

	return p.writer.WriteMessages(ctx, msg)
}

func (p *Producer) Close() error {
	return p.writer.Close()
}