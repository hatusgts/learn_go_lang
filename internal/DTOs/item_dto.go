package dtos

import "go_project/internal/models"

type ItemResponseDTO struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Quantity    int    `json:"quantity"`
	SKU         string `json:"sku"`
}

func ItemFromDomain(item models.Item) ItemResponseDTO {
	return ItemResponseDTO{
		ID:          item.ID,
		Name:        item.Name,
		Description: item.Description,
		Quantity:    item.Quantity,
		SKU:         item.SKU,
	}
}

type ItemRequestDTO struct {
	Name        string
	Description string
	Quantity    int
	SKU         string
}

func ItemToDomain(i ItemRequestDTO) models.Item {
	return models.Item{
		Name:        i.Name,
		Description: i.Description,
		Quantity:    i.Quantity,
		SKU:         i.SKU,
	}
}
