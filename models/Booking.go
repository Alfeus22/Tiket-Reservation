package models

import (
	"time"
)

type Booking struct {
	ID_BOOKING    uint      `gorm:"primaryKey" json:"id_booking"`
	ID_TIKET      uint      `gorm:"not null" json:"id_tiket"`
	ID_USER       uint      `gorm:"not null" json:"id_user"`
	Amount        int       `gorm:"not null" json:"amount"`
	CreateAt      time.Time `json:"created_at"`
	StatusPayment string    `gorm:"type:varchar(100);not null;default:'PENDING'" json:"status_payment"`
}
