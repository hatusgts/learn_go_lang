package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	dtos "go_project/internal/DTOs"
	"go_project/internal/service"
)

type UserHandler struct {
	Service *service.UserService
}

func NewUserHandler(service *service.UserService) *UserHandler {
	return &UserHandler{Service: service}
}

func (h *UserHandler) RegisterUserRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /users", h.CreateUser)
	mux.HandleFunc("GET /users", h.GetAllUsers)
	mux.HandleFunc("GET /users/{id}", h.GetUser)
	mux.HandleFunc("POST /users/edit", h.UpdateUser)
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user dtos.UserCreateRequestDTO

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Failed To Create User: "+err.Error(), http.StatusInternalServerError)
		return
	}

	createdUser, err := h.Service.CreateUser(dtos.UserCreateToDomain(user))
	if err != nil {
		http.Error(w, "Failed to create user: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(dtos.UserFromDomain(createdUser))
}

func (h *UserHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	listUsers, err := h.Service.GetAllUsers()
	if err != nil {
		http.Error(w, "Failed to get Users: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response := make([]dtos.UserResponseDTO, len(listUsers))

	for i, user := range listUsers {
		response[i] = dtos.UserFromDomain(user)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	strId := r.PathValue("id")

	id, err := strconv.ParseUint(strId, 10, 32)
	if err != nil {
		http.Error(w, "Invalid ID.", http.StatusBadRequest)
		return
	}

	user, err := h.Service.GetUserById(id)
	if err != nil {
		http.Error(w, "Failed to fetch user: "+err.Error(), http.StatusInternalServerError)
		return
	}

	response := dtos.UserFromDomain(user)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	var user dtos.UserEditRequestDTO

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Failed to Edit error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	if err := dtos.ValidateEditUserDTO(user); err != nil {
		http.Error(w, "Bad Request."+err.Error(), http.StatusBadRequest)
		return
	}

	editedUser, err := h.Service.EditUser(dtos.UserEditToDomain(user))
	if err != nil {
		http.Error(w, "Failed to edit error: "+err.Error(), http.StatusInternalServerError)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dtos.UserFromDomain(editedUser))
}
