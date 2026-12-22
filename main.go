package main

import (
	"context"
	"log"
	"os"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var db *mongo.Database

func main() {
	mongoServer := os.Getenv("GK_MONGO_SERVER")

	mongoClient, err := mongo.Connect(options.Client().ApplyURI(mongoServer))
	if err != nil {
		log.Fatal("failed connecting to mongo", err)
	}
	if err := mongoClient.Ping(context.Background(), nil); err != nil {
		log.Fatal("failed connecting to mongo", err)
	}
	log.Println("db connection opened")

	db = mongoClient.Database("gatekeeper")

}
