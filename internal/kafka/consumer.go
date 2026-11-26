package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/davidxml/Mac11/internal/models"
	"github.com/segmentio/kafka-go"
)

type EventHandler func(ctx context.Context, event models.Event) error

type Consumer struct {
	reader *kafka.Reader
}

func NewConsumer(brokers []string, topic, groupID string) (*Consumer, error) {
	if len(brokers) == 0 {
		return nil, errors.New("at least one kafka broker is required")
	}
	if topic == "" || groupID == "" {
		return nil, errors.New("kafka topic and groupID are required")
	}

	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		Topic:          topic,
		GroupID:        groupID,
		MinBytes:       1,
		MaxBytes:       10e6,
		MaxWait:        500 * time.Millisecond,
		CommitInterval: 0,
	})

	return &Consumer{reader: r}, nil
}

func (c *Consumer) Start(ctx context.Context, handler EventHandler) error {
	for {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) || ctx.Err() != nil {
				return nil // Clean shutdown
			}
			slog.Error("failed to fetch kafka message", "error", err)

			// Backoff to prevent 100% CPU spin if broker is unreachable
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(2 * time.Second):
				continue
			}
		}

		var event models.Event
		if err := json.Unmarshal(msg.Value, &event); err != nil {
			slog.Error("poison pill: invalid event json, skipping",
				"topic", msg.Topic,
				"partition", msg.Partition,
				"offset", msg.Offset,
				"error", err,
			)
			// Commit malformed messages so they don't block the partition forever
			_ = c.reader.CommitMessages(ctx, msg)
			continue
		}

		if err := event.Validate(); err != nil {
			slog.Error("invalid event contract, skipping",
				"event_id", event.ID,
				"error", err,
			)
			_ = c.reader.CommitMessages(ctx, msg)
			continue
		}

		// Bound individual event processing so a hung SMTP call cannot stall the worker forever
		msgCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		err = handler(msgCtx, event)
		cancel()

		if err != nil {
			slog.Error("event handler failed; offset not committed for retry",
				"event_id", event.ID,
				"event_type", event.Type,
				"error", err,
			)
			continue
		}

		// Commit offset ONLY after handler succeeds (at-least-once guarantee)
		if err := c.reader.CommitMessages(ctx, msg); err != nil {
			slog.Error("failed to commit kafka offset",
				"event_id", event.ID,
				"offset", msg.Offset,
				"error", err,
			)
		}
	}
}

func (c *Consumer) Close() error {
	if c.reader == nil {
		return nil
	}
	return c.reader.Close()
}
