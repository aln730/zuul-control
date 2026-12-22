package main

type Locker struct {
	ID   string `bson:"_id"`
	Name string `bson:"name"`
}
