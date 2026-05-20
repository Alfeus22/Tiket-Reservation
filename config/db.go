package config

import (
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var UserCollection *mongo.Collection
var EventCollection *mongo.Collection

func ConnectDB() *mongo.Collection {
	clientOptions := options.Client().ApplyURI("mongodb")

}
