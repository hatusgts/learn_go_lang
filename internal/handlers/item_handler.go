package handlers

import (
	"encoding/json"
	"net/http"

	// Import service and models
	dtos "go_project/internal/DTOs"
	"go_project/internal/service"
)

type ItemHandler struct {
	Service *service.ItemService
}

// NewItemHandler is the constructor
func NewItemHandler(service *service.ItemService) *ItemHandler {
	return &ItemHandler{Service: service}
}

func (h *ItemHandler) RegisterItemRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /items", h.CreateItem)
	mux.HandleFunc("GET /items", h.GetAllItems)
}

// CreateItem handles POST /items
func (h *ItemHandler) CreateItem(w http.ResponseWriter, r *http.Request) {
	// 1. Parse JSON from Request Body
	var item dtos.ItemRequestDTO

	// Check if the body is valid JSON
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	// 2. Call the Service
	createdItem, err := h.Service.CreateItem(dtos.ItemToDomain(item))
	if err != nil {
		http.Error(w, "Failed to create item: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// 3. Send Response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) // 201 Created
	json.NewEncoder(w).Encode(createdItem)
}

func (h *ItemHandler) GetAllItems(w http.ResponseWriter, r *http.Request) {

	// 1. Since i dont need to check the boddy, ill just return the result of the method
	listItems, err := h.Service.GetAllItems()
	if err != nil {
		http.Error(w, "Failed to create item: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response := make([]dtos.ItemResponseDTO, len(listItems))

	for i, item := range listItems {
		response[i] = dtos.ItemFromDomain(item)
	}

	// 3. Send Response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK) // 201 Created
	json.NewEncoder(w).Encode(response)
}
