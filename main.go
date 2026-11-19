package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"aurora-black-server.com/main/internal/auth"
	"aurora-black-server.com/main/internal/database"
)

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() error {
	connectionString := os.Getenv("DATABASE_URL")
	if connectionString == "" {
		return fmt.Errorf("DATABASE_URL is missing")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	pool, err := database.Open(ctx, connectionString)
	cancel()

	if err != nil {
		return err
	}
	defer pool.Close()

	authHandler := auth.NewHandler(pool)

	router := chi.NewRouter()
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello Aurora!")
	})

	router.Post("auth/login", authHandler.Login)

	server := &http.Server{
		Addr:              ":3000",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return server.ListenAndServe()
}
