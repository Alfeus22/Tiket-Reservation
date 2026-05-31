package repositories

import (
	"github.com/Alfeus22/Tiket-go/config"
	"github.com/Alfeus22/Tiket-go/models"
)

type BookingRepository struct{}

func NewBookingRepository() *BookingRepository {
	return &BookingRepository{}
}

func (r *BookingRepository) CreateRepository(Booking *models.Booking) error {
	return config.DB.Create(Booking).Error
}
