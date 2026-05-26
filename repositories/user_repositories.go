package repositories

import (
	"github.com/Alfeus22/Tiket-go/config"
	"github.com/Alfeus22/Tiket-go/models"
)

type UserRepository struct{}

func NewUserReposiroty() *UserRepository {
	return &UserRepository{}
}

func (r *UserRepository) Create(User *models.User) error {
	return config.DB.Create(User).Error
}

func (r *UserRepository) FindByIdentity(identity string) (*models.User, error) {
	var user models.User

	err := config.DB.Where("username = ? OR email = ?", identity, identity).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
