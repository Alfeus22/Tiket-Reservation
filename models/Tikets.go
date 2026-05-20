package models

import (
	"go.mongodb.org/mongo-driver/v2/bson"
)

type Tiket struct {
	ID       bson.ObjectID `bson:"_id,omitempt" json:"id_omitempty"`
	ID_EVENT bson.ObjectID `bson:"id_event" json:"id_event" binding:"required"`
	Stock    int           `bson:"stock" json:"stock" binding:"required,min=1"`
	Price    int           `bson:"price" json:"price" binding:"required"`
	Image    string        `bson:"image" json:"image"`
}
