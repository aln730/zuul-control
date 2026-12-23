package db

import "go.mongodb.org/mongo-driver/v2/mongo"

var DB *mongo.Database

type Locker struct {
	ID   string `bson:"_id"`
	Name string `bson:"name"`
}

type User struct {
	Groups   []string `bson:"groups"`
	Disabled bool     `bson:"disabled"`
}

type Key struct {
	UserID string `bson:"userId"`
}

type UserTicket struct {
	Granted bool `bson:"granted"`
}

type GroupTicket struct {
	Granted bool `bson:"granted"`
}
