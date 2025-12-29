package models

import "gorm.io/gorm"

type Item struct {
	gorm.Model
	Name        string `json:"name" gorm:"not null"`
	Description string `json:"description"`
	Quantity    int    `json:"quantity" gorm:"default:0"`
	SKU         string `json:"sku" gorm:"uniqueIndex"`
}
