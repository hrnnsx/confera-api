package server

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "github.com/joho/godotenv/autoload"

	"confera/cmd/handler"
	"confera/cmd/repository"
	services "confera/cmd/service"
	"confera/internal/database"
)

type Server struct {
	port        int
	db          database.Service
	authHandler *handler.AuthHandler
}

func NewServer() *http.Server {
	port, _ := strconv.Atoi(os.Getenv("PORT"))

	authRepo := &repository.SupabaseAuthRepository{
		BaseURL: os.Getenv("SUPABASE_URL"),
		APIKey:  os.Getenv("SUPABASE_API_KEY"),
		Client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
	authService := &services.AuthService{
		AuthRepo: authRepo,
	}
	authHandler := &handler.AuthHandler{
		AuthService: authService,
	}

	NewServer := &Server{
		port: port,
		db:   database.New(),

		authHandler: authHandler,
	}

	// Declare Server config
	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", NewServer.port),
		Handler:      NewServer.RegisterRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return server
}
