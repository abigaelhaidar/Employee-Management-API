package services

import (
	"errors"

	"employee-management-api/dto"
	"employee-management-api/models"
	"employee-management-api/repositories"

	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	userRepo repositories.UserRepository
}

func NewUserService(repo repositories.UserRepository) UserService {
	return &userService{
		userRepo: repo,
	}
}

func (s *userService) Register(req dto.RegisterRequest) (*models.User, error) {

	// cek email

	existingUser, _ := s.userRepo.FindByEmail(req.Email)

	if existingUser != nil {
		return nil, errors.New("email already registered")
	}

	// hash password

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return nil, err
	}

	user := models.User{
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashedPassword),
		Role:     "user",
	}

	err = s.userRepo.Create(&user)

	if err != nil {
		return nil, err
	}

	return &user, nil
}


func (s *userService) Login(req dto.LoginRequest) (*models.User, error) {

	user, err := s.userRepo.FindByEmail(req.Email)

	if err != nil {
		return nil, errors.New("email or password is incorrect")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(req.Password),
	)

	if err != nil {
		return nil, errors.New("email or password is incorrect")
	}

	return user, nil
}