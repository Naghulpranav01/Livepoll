package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name         string             `bson:"name" json:"name"`
	Email        string             `bson:"email" json:"email"`
	PasswordHash string             `bson:"password_hash" json:"-"`
	CreatedAt    time.Time          `bson:"created_at" json:"created_at"`
}

type PollOption struct {
	ID    string `bson:"id" json:"id"`
	Text  string `bson:"text" json:"text"`
	Votes int64  `bson:"votes" json:"votes"`
}

type Poll struct {
	ID        string             `bson:"_id" json:"id"`
	OwnerID   primitive.ObjectID `bson:"owner_id" json:"owner_id"`
	Question  string             `bson:"question" json:"question"`
	Options   []PollOption       `bson:"options" json:"options"`
	IsClosed  bool               `bson:"is_closed" json:"is_closed"`
	Total     int64              `bson:"-" json:"total_votes"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
}

type SignupRequest struct {
	Name     string `json:"name" binding:"required,min=2,max=60"`
	Email    string `json:"email" binding:"required,email,max=120"`
	Password string `json:"password" binding:"required,min=6,max=72"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type CreatePollRequest struct {
	Question string   `json:"question" binding:"required,min=3,max=200"`
	Options  []string `json:"options" binding:"required,min=2,max=10"`
}

type VoteRequest struct {
	OptionID string `json:"option_id" binding:"required"`
	VoterID  string `json:"voter_id"`
}
