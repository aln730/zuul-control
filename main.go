package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/aln730/zuul-control/access"
	"github.com/aln730/zuul-control/db"
	"github.com/aln730/zuul-control/routes"
	"github.com/aln730/zuul-control/state"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func onMessage(client mqtt.Client, message mqtt.Message) {
	topic := message.Topic()
	log.Println("got a message from server", message.Topic(), string(message.Payload()))

	var payload struct {
		Association string `json:"association"`
	}
	if err := json.Unmarshal(message.Payload(), &payload); err != nil {
		log.Println("got an invalid packet!", topic, string(message.Payload()))
		return
	}

	if strings.HasSuffix(topic, "/access_requested") {
		zuulId := topic[3 : len(topic)-len("/access_requested")]

		var key db.Key
		err := db.DB.Collection("keys").FindOne(context.Background(), bson.M{
			"doorsId": payload.Association,
			"enabled": true,
		}).Decode(&key)
		// doesn't exist?? (electric boogaloo)
		if err == mongo.ErrNoDocuments {
			return
		}
		if err != nil {
			log.Println("failed to look up key", err)
			return
		}

		granted, err := access.Check(key.UserID, zuulId, "lockerId")
		if err != nil {
			log.Println("failed to check access", err)
			return
		}
		log.Println("access for user", key.UserID, "on", zuulId, "granted:", granted)

		if granted {
			client.Publish("gk/"+zuulId+"/unlock", 0, false, "")
		}
	} else if strings.HasSuffix(topic, "/heartbeat") {
		zuulId := topic[3 : len(topic)-len("/heartbeat")]
		state.SetHeartbeat(zuulId)
		log.Println("acking a heartbeat from", zuulId)
	}
}

func main() {
	mongoServer := os.Getenv("GK_MONGO_SERVER")

	mongoClient, err := mongo.Connect(options.Client().ApplyURI(mongoServer))
	if err != nil {
		log.Fatal("failed connecting to mongo: ", err)
	}
	if err := mongoClient.Ping(context.Background(), nil); err != nil {
		log.Fatal("failed connecting to mongo: ", err)
	}
	log.Println("db connection opened")

	db.DB = mongoClient.Database("gatekeeper")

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

		cursor, err := db.DB.Collection("lockers").Find(context.Background(), bson.M{})
		if err != nil {
			log.Println("failed to fetch lockers: ", err)
			return
		}
		var lockers []db.Locker
		if err := cursor.All(context.Background(), &lockers); err != nil {
			log.Println("failed to read lockers: ", err)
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

	http.HandleFunc("GET /lockers/{zuulId}/status", routes.LockerStatus)

	port := os.Getenv("GK_HTTP_PORT")
	if port == "" {
		port = "3000"
	}
	log.Println("listening on", port)
	log.Fatal(http.ListenAndServe("0.0.0.0:"+port, nil))
}
