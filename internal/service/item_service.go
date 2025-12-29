package service

import (
	"go_project/internal/models" // <--- Make sure this matches your go.mod name!

	"gorm.io/gorm"
)

type ItemService struct {
	DB *gorm.DB
}

// NewItemService is a helper function (like a Constructor)
func NewItemService(db *gorm.DB) *ItemService {
	return &ItemService{DB: db}
}

// CreateItem - Adds a new item to the database
func (s *ItemService) CreateItem(item models.Item) (models.Item, error) {
	// .Create() is a GORM method. It generates the SQL INSERT statement.
	result := s.DB.Create(&item)

	// result.Error will be nil if everything went well
	return item, result.Error
}

// GetAllItems - Returns a list of all items
func (s *ItemService) GetAllItems() ([]models.Item, error) {
	var items []models.Item

	// .Find() queries the DB and fills the 'items' slice
	result := s.DB.Find(&items)

	return items, result.Error
}

func (s *ItemService) GetItemByID(id uint) (models.Item, error) {
	var item models.Item

	result := s.DB.First(&item, id)

	return item, result.Error

}
