package main

import (
	"context"
	"log"
	"os"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var db *mongo.Database

func onMessage(client mqtt.Client, message mqtt.Message) {
	log.Println("got a message from server", message.Topic(), string(message.Payload()))
}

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

	log.Println("opening MQTT @", os.Getenv("GK_MQTT_SERVER"))
	opts := mqtt.NewClientOptions().
		AddBroker(os.Getenv("GK_MQTT_SERVER")).
		SetUsername(os.Getenv("GK_MQTT_USERNAME")).
		SetPassword(os.Getenv("GK_MQTT_PASSWORD")).
		SetConnectRetry(true).
		SetConnectRetryInterval(time.Second).
		SetMaxReconnectInterval(time.Second)
	opts.OnConnect = func(client mqtt.Client) {
		log.Println("connected to MQTT broker")

		cursor, err := db.Collection("lockers").Find(context.Background(), bson.M{})
		if err != nil {
			log.Println("failed to fetch lockers", err)
			return
		}
		var lockers []Locker
		if err := cursor.All(context.Background(), &lockers); err != nil {
			log.Println("failed to read lockers", err)
			return
		}
		for _, locker := range lockers {
			log.Println("subscribing to locker", locker.ID)
			prefix := "gk/" + locker.ID + "/"
			client.Subscribe(prefix+"access_requested", 0, onMessage)
			client.Subscribe(prefix+"heartbeat", 0, onMessage)
		}
	}

	opts.OnConnectionLost = func(client mqtt.Client, err error) {
		log.Println("client went offline?", err)
	}
	client := mqtt.NewClient(opts)
	client.Connect()
	select {}
}
