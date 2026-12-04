package models

import "time"

type Vote struct {
	PollID    string    `bson:"pollId"`
	Option    int       `bson:"option"`
	VoterKey  string    `bson:"voterKey"`
	CreatedAt time.Time `bson:"createdAt"`
}