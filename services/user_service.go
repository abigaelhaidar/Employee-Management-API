package services

import (
	"employee-management-api/dto"
	"employee-management-api/models"
)

type UserService interface {
	Register(req dto.RegisterRequest) (*models.User, error)

	Login(req dto.LoginRequest) (*models.User, error)
}