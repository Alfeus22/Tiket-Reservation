package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Events struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"_id,omitempty"`
	NameEvent string        `bson:"name_event" json:"name_event"`
	DateEvent time.Time     `bson:"time_event" json:"time_event"`
	Desc      string        `bson:"desc" json:"desc"`
	Organizer string        `bson:"organizer" json:"organizer"`
	Location  string        `bson:"location" json:"location"`
	CreatedAt time.Time     `bson:"time" json:"time"`
}
