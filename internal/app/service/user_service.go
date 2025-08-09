package service

import (
	"myapp/internal/app/models"
	"myapp/internal/app/repository"
)

func ListUsers() ([]models.User, error) {
	return repository.GetAllUsers()
}

func AddUser(user *models.User) error {
	return repository.CreateUser(user)
}
