package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"library-management-api/internal/database"
	"library-management-api/internal/repository"
	"library-management-api/internal/router"
	"library-management-api/internal/services"
)

func main() {
	ctx := context.Background()

	db, err := database.Open(ctx)

	if err != nil {
		log.Fatal("Failed to connect to PostgreSQL")
	}

	defer db.Close()

	repo := repository.New(db)

	service := services.NewPostgresService(repo)

	auth, err := services.NewAuthService(
		repo,
		os.Getenv("JWT_SECRET"),
	)

	if err != nil {
		log.Fatal(err)
	}

	handler := router.NewPostgresRouter(
		service,
		auth,
		db,
	)

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("PostgreSQL connected successfully")
	log.Println("Library Management API v2 started")
	log.Println("Server: http://localhost:" + port)

	log.Fatal(server.ListenAndServe())
}
