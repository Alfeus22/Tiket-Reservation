package models

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type UserRole string

const (
	RoleAdmin      UserRole = "ADMIN"
	RoleCustomer   UserRole = "CUSTOMER"
	RoleSuperAdmin UserRole = "SUPER_ADMIN"
	RoleraSeller   UserRole = "SELLER"
)

type User struct {
	ID                   uint      `gorm:"primaryKey" json:"id"`
	Username             string    `gorm:"type:varchar(100); not null" json:"username" binding:"required"`
	Password             string    `gorm:"type:varchar(100); not null" json:"password" binding:"required"`
	Email                string    `gorm:"type:varchar(100);unique; not null" json:"email" binding:"required"`
	CreatedAt            time.Time `json:"created_at"`
	Role                 UserRole  `gorm:"type:varchar(50);not null;default:'CUSTOMER'" json:"role"`
	jwt.RegisteredClaims `gorm:"-" json:"-"`
}
