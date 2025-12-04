package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"bitwise/internal/auth"
	"bitwise/internal/config"
	"bitwise/internal/db"
	httpRouter "bitwise/internal/http"
	"bitwise/internal/roles"
	"bitwise/internal/users"

	_ "github.com/lib/pq"
)

func main() {
	cfg := config.Load()

	// Database connection
	database, err := sql.Open("postgres", cfg.DBUrl)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.Close()

	if err := database.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	queries := db.New(database)

	// Services
	authService := auth.NewService(queries, cfg.JWTSecret)
	rolesService := roles.NewService(queries)
	usersService := users.NewService(queries)

	// Handlers
	authHandler := auth.NewHandler(authService)
	rolesHandler := roles.NewHandler(rolesService)
	usersHandler := users.NewHandler(usersService)

	// Router
	router := httpRouter.NewRouter(authHandler, rolesHandler, usersHandler, cfg.JWTSecret)

	fmt.Printf("Server starting on port %s\n", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, router))
}