package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Username string `json:"username"`
	Email    string `json:"email"`
	R_HandID *uint
	R_Hand   Item `json:"r_hand" gorm:"foreignKey:R_HandID"`
	L_HandID *uint
	L_Hand   Item `json:"l_hand" gorm:"foreignKey:L_HandID"`
}
