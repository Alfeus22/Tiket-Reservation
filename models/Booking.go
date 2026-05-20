package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Booking struct {
	ID_BOOKING    bson.ObjectID `bson:"_id,omitempt" json:"_id,omitempty"`
	ID_TIKET      bson.ObjectID `bson:"id_tiket" json:"id_tiket"`
	ID_USER       bson.ObjectID `bson:"id_user" json:"id_user"`
	Amount        int           `bson:"amount" json:"amount"`
	CreateAt      time.Time     `bson:"time" json:"time"`
	StatusPayment string        `bson:"status_payment" json:"status_payment"`
}
