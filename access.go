package main

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func checkAccess(userId string, zuulId string, field string) (bool, error) {
	ctx := context.Background()

	var user User
	err := db.Collection("users").FindOne(ctx, bson.M{"id": userId}).Decode(&user)
	if err == mongo.ErrNoDocuments {
		return false, nil
	}
	if err != nil {
		return false, nil
	}
	if user.Disabled {
		return false, nil
	}

	zuulIds := []string{zuulId, "*"}
	byPriority := options.FindOne().SetSort(bson.D{{Key: "priority", Value: -1}})

	var userTicket UserTicket
	err = db.Collection("userTickets").FindOne(ctx, bson.M{
		"userId": bson.M{"$in": []string{userId, "*"}},
		field:    bson.M{"$in": zuulIds},
	}, byPriority).Decode(&userTicket)
	if err == nil {
		return userTicket.Granted, nil
	}
	if err != mongo.ErrNoDocuments {
		return false, err
	}

	var groupTicket GroupTicket
	err = db.Collection("groupTickets").FindOne(ctx, bson.M{
		"groupId": bson.M{"$in": append(user.Groups, "*")},
		field:     bson.M{"$in": zuulIds},
	}, byPriority).Decode(&groupTicket)
	if err == mongo.ErrNoDocuments {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return groupTicket.Granted, nil
}
