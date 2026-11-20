package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

type Currency 			string
type Frequency			string
type Category			string
type SubStatus 			string 

const (
	FrequencyDaily		Frequency = "daily"
	FrequeencyWeekly	Frequency = "weekly"
	FrequencyMonthly	Frequency = "monthly"
	FrequencyYearly		Frequency = "yearly"
)

const (
	CurrencyNGN			Currency = "NGN"
	CurrencyUSD			Currency = "USD"
	CurrencyEUR			Currency = "EUR"
	CurrrencyOther		Currency = "OTHER"
)

const (
	CategoryTech		Category = "Technology"
	CategorySport		Category = "Sport"
	CategoryElect		Category = "Electricity"
	CategoryAirtime		Category = "Airtime"
	CategoryNews		Category = "News"
	CategoryOther		Category = "Other"
)

const (
	StatusActive		SubStatus = "active"
	StatusCancelled		SubStatus = "cancelled"
	StatusExpired		SubStatus = "expired"	
)

type SubscriptionSchema struct {
	ID					primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID				primitive.ObjectID `bson:"user" json:"user"`
	Name				string `bson:"name" json:"name"`
	Currency			Currency `bson:"currency" json:"currency"`
	Price				float64 `bson:"price" json:"price"`
	Frequency			Frequency `bson:"frequency" json:"frequency"`
	Category			Category `bson:"category" json:"category"`
	PaymentMethod		string `bson:"paymentMethod" json:"paymentMethod"`
	Status				SubStatus `bson:"subStatus" json:"subStatus"`
	StartDate			time.Time `bson:"startTime" json:"startTime"`
	RenewalDate			time.Time `bson:"renewalDate" json:"renewalDate"`
	CreatedAt			time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt			time.Time `bson:"updatedAt" json:"updatedAt"`
}
