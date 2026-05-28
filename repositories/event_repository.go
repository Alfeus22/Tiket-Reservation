package repositories

import (
	"github.com/Alfeus22/Tiket-go/config"
	"github.com/Alfeus22/Tiket-go/models"
)

type EventRepository struct{}

func NewEventRepository() *EventRepository {
	return &EventRepository{}
}

func (r *EventRepository) Create(Event *models.Events) error {
	return config.DB.Create(Event).Error
}
