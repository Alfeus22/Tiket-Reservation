package models

import (
	"time"
)

type Events struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	NameEvent string    `gorm:"type:varchar(100);not null" json:"name_event"`
	DateEvent time.Time `json:"time_event"`
	Desc      string    `gorm:"type:varchar(100);not null" json:"desc"`
	Organizer string    `gorm:"type:varchar(100);not null" json:"organizer"`
	Location  string    `gorm:"type: varchar(100);not null" json:"location"`
	CreatedAt time.Time `json:"time"`
}
