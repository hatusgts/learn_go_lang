package main

import (
	"log"
	"net/http"

	// Import your internal packages
	"go_project/internal/db"
	"go_project/internal/handlers"
	"go_project/internal/service"

	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	// 1. Initialize Database
	// This calls the function we wrote in internal/db/postgres.go
	database, err := db.InitDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	mux := http.NewServeMux()
	// 2. Dependency Injection (Manual Wiring)
	// "Service, here is your Database"
	itemService := service.NewItemService(database)
	userService := service.NewUserService(database)

	// "Handler, here is your Service"
	itemHandler := handlers.NewItemHandler(itemService)
	userHandler := handlers.NewUserHandler(userService)

	// 3. Define Routes
	itemHandler.RegisterItemRoutes(mux)
	userHandler.RegisterUserRoutes(mux)

	handler := middleware.Logger(mux)

	// 4. Start the Server
	log.Println("Server starting on port 8080...")
	// ListenAndServe blocks here and runs the server
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}
