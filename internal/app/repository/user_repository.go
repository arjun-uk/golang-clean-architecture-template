package repository

import (
	"myapp/internal/app/models"
	"myapp/internal/pkg/db"
)

func GetAllUsers() ([]models.User, error) {
	var users []models.User
	if err := db.DB.Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

func CreateUser(user *models.User) error {
	return db.DB.Create(user).Error
}
