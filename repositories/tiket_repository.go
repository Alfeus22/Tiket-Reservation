package repositories

import (
	"github.com/Alfeus22/Tiket-go/config"
	"github.com/Alfeus22/Tiket-go/models"
)

type TiketRepository struct{}

func NewTiketRepository() *TiketRepository {
	return &TiketRepository{}
}

func (r *TiketRepository) CreateOrderTiket(Tiket *models.Tiket) error {
	return config.DB.Create(Tiket).Error
}
