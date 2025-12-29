package service

import (
	"go_project/internal/models" // <--- Make sure this matches your go.mod name!

	"gorm.io/gorm"
)

type UserService struct {
	DB *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{DB: db}
}

func (s *UserService) CreateUser(user models.User) (models.User, error) {
	result := s.DB.Create(&user)

	return user, result.Error
}

func (s *UserService) GetAllUsers() ([]models.User, error) {
	var users []models.User

	result := s.DB.Find(&users)

	return users, result.Error
}

func (s *UserService) GetUserById(id uint64) (models.User, error) {
	var user models.User

	result := s.DB.First(&user, id)

	return user, result.Error
}

func (s *UserService) EditUser(u models.User) (models.User, error) {
	var user models.User

	if err := s.DB.First(&user, u.ID).Error; err != nil {
		return models.User{}, err
	}

	user.Username = u.Username
	user.Email = u.Email
	user.R_HandID = u.R_HandID
	user.L_HandID = u.L_HandID

	result := s.DB.Save(&user)

	s.DB.Preload("R_Hand").Preload("L_Hand").First(&user, user.ID)

	return user, result.Error

}
