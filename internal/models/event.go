package models

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type EventType string

const (
	EventUserRegistered        EventType = "user.registered"
	EventSubscriptionCreated   EventType = "subscription.created"
	EventSubscriptionRenewing  EventType = "subscription.renewing"
	EventSubscriptionCancelled EventType = "subscription.cancelled"
)

type Event struct {
	ID         string          `json:"id"`
	Type       EventType       `json:"type"`
	Version    int             `json:"version"`
	OccurredAt time.Time       `json:"occuredAt"`
	Data       json.RawMessage `json:"data"`
}

type UserRegisteredPayload struct {
	UserID string `json:"userId"`
	Name   string `json:"name"`
	Email  string `json:"email"`
}

type SubscriptionEventPayload struct {
	SubscriptionID string    `json:"subscriptionId"`
	UserID         string    `json:"userId"`
	UserName       string    `json:"userName"`
	UserEmail      string    `json:"userEmail"`
	Name           string    `json:"name"`
	Currency       Currency  `json:"currency"`
	PriceMinor     int64     `json:"priceMinor"`
	Frequency      Frequency `json:"frequency"`
	RenewalDate    time.Time `json:"renewalDate"`
}

func NewEvent(eventType EventType, payload any) (Event, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return Event{}, fmt.Errorf("marshal event payload (%s): %w", eventType, err)
	}

	return Event{
		ID:         uuid.NewString(),
		Type:       eventType,
		Version:    1,
		OccurredAt: time.Now().UTC(),
		Data:       raw,           
	}, nil
}

func (e *Event) Validate() error {
	if e.ID == "" {
		return errors.New("event id is required")
	}

	if e.Type == "" {
		return errors.New("event type is required")
	}

	if len(e.Data) == 0 {
		return errors.New("event data payload is empty")
	}
	return nil
}
