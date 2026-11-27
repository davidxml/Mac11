package models

import (
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Currency string
type Frequency string
type Category string
type SubStatus string

const (
	FrequencyDaily   Frequency = "daily"
	FrequencyWeekly  Frequency = "weekly"
	FrequencyMonthly Frequency = "monthly"
	FrequencyYearly  Frequency = "yearly"
)

const (
	CurrencyNGN   Currency = "NGN"
	CurrencyUSD   Currency = "USD"
	CurrencyEUR   Currency = "EUR"
	CurrencyOther Currency = "other"
)

const (
	CategoryTech    Category = "Technology"
	CategorySport   Category = "Sport"
	CategoryElect   Category = "Electricity"
	CategoryAirtime Category = "Airtime"
	CategoryNews    Category = "News"
	CategoryOther   Category = "Other"
)

const (
	StatusActive    SubStatus = "active"
	StatusCancelled SubStatus = "cancelled"
	StatusExpired   SubStatus = "expired"
)

type Subscription struct {
	ID            primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID        primitive.ObjectID `bson:"user" json:"user"`
	Name          string             `bson:"name" json:"name"`
	Currency      Currency           `bson:"currency" json:"currency"`
	Price         int64              `bson:"price" json:"price"`
	Frequency     Frequency          `bson:"frequency" json:"frequency"`
	Category      Category           `bson:"category" json:"category"`
	PaymentMethod string             `bson:"paymentMethod" json:"paymentMethod"`
	Status        SubStatus          `bson:"subStatus" json:"subStatus"`
	StartDate     time.Time          `bson:"startTime" json:"startTime"`
	RenewalDate   time.Time          `bson:"renewalDate" json:"renewalDate"`
	CreatedAt     time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt     time.Time          `bson:"updatedAt" json:"updatedAt"`
}

func (s *Subscription) Validate() error {
	switch s.Currency {
	case CurrencyEUR, CurrencyNGN, CurrencyUSD, CurrencyOther:

	default:
		return errors.New("invalid currency: must be NGN, USD, EUR or other")
	}

	switch s.Frequency {
	case FrequencyDaily, FrequencyWeekly, FrequencyMonthly, FrequencyYearly:

	default:
		return errors.New("invalid frequency: must be daily, weekly, monthly or yearly")

	}

	switch s.Category {
	case CategoryAirtime, CategoryNews, CategorySport, CategoryTech, CategoryElect, CategoryOther:

	default:
		return errors.New("invalid category")

	}

	return nil
}
