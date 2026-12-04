package models

import "time"

type Poll struct {
	ID        string    `bson:"_id" json:"id"`
	Question  string    `bson:"question" json:"question"`
	Options   []string  `bson:"options" json:"options"`
	OwnerID   string    `bson:"ownerId" json:"ownerId"`
	Closed    bool      `bson:"closed" json:"closed"`
	CreatedAt time.Time `bson:"createdAt" json:"createdAt"`
}