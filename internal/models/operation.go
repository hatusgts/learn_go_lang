package models

import "gorm.io/gorm"

type Operation struct {
	gorm.Model
	Type   string // "ADD", "REMOVE", "CHECKOUT"
	UserID uint   // Foreign Key to User
	ItemID uint   // Foreign Key to Item
}
