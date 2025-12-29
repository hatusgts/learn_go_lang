package dtos

import (
	"errors"
	"go_project/internal/models"

	"gorm.io/gorm"
)

type UserResponseDTO struct {
	ID       uint
	Username string
	Email    string
	R_hand   ItemResponseDTO
	L_Hand   ItemResponseDTO
}

func UserFromDomain(user models.User) UserResponseDTO {
	return UserResponseDTO{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		R_hand:   ItemFromDomain(user.R_Hand),
		L_Hand:   ItemFromDomain(user.L_Hand),
	}
}

type UserCreateRequestDTO struct {
	Username string
	Email    string
}

func UserCreateToDomain(u UserCreateRequestDTO) models.User {
	return models.User{
		Username: u.Username,
		Email:    u.Email,
	}
}

type UserEditRequestDTO struct {
	Id       uint   `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	R_hand   *uint  `json:"r_hand"`
	L_Hand   *uint  `json:"l_hand"`
}

func UserEditToDomain(u UserEditRequestDTO) models.User {
	return models.User{
		Model:    gorm.Model{ID: u.Id},
		Username: u.Username,
		Email:    u.Email,
		R_HandID: u.R_hand,
		L_HandID: u.L_Hand,
	}
}

func ValidateEditUserDTO(u UserEditRequestDTO) error {
	if u.Username == "" {
		return errors.New("Username Required")
	}

	if len(u.Username) < 3 {
		return errors.New("Username must be at least 3 characters long.")
	}

	if u.Email == "" {
		return errors.New("Email Required")
	}

	return nil

}
