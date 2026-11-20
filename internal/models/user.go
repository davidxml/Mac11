package models

import (
	"time"
)

type UserSchema struct {
	ID       	string `bson:"_id,omitempty" json:"id"`
	Name	 	string `bson:"name" json:"name"`
	Email    	string `bson:"email" json:"email"`
	Password 	string `bson:"password" json:"-"`
	CreatedAt 	time.Time `bson:"createdAt" json:"createdAt"`
	UpdatedAt 	time.Time `bson:"updatedAt" json:"updatedAt"`	
}

type SignUpRequest struct {
	Name	 	string `json:"name" validate:"required"`
	Email		string `json:"email" validate:"required,email"`
	Password 	string `json:"password" validate:"required"`

}

type SignInRequest struct {
	Email		string `json:"name" validate:"required"`
	Password	string `json:"passsword" validate:"required"`
}