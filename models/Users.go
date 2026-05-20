package models

import (
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type UserRole string

const (
	RoleAdmin      UserRole = "ADMIN"
	RoleCustomer   UserRole = "CUSTOMER"
	RoleSuperAdmin UserRole = "SUPER_ADMIN"
	RoleraSeller   UserRole = "SELLER"
)

type User struct {
	ID                   bson.ObjectID  `bson:"_id,omitempty" json:"_id,omitempty"`
	Username             string         `bson:"username" json:"username"`
	Password             string         `bson:"username" json:"password"`
	Email                string         `bson:"email" json:"email"`
	Createat             bson.Timestamp `bson:"create_at" json:"created_at"`
	Role                 UserRole       `bson:"role" json:"role"`
	jwt.RegisteredClaims `bson:"-" json:"-"`
}
