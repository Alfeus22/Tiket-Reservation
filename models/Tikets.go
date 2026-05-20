package models

type Tiket struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	ID_EVENT uint   `gorm:"not null" json:"id_event" binding:"required"`
	Stock    int    `gorm:"not null" json:"stock" binding:"required,min=1"`
	Price    int    `gorm:"not null" json:"price" binding:"required"`
	Image    string `gorm:"type:varchar(255);not null" json:"image"`
}
