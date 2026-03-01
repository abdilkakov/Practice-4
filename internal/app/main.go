package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gorilla/mux"

	"golang/internal/handler"
	"golang/internal/middleware"
	"golang/internal/repository"
	_postgres "golang/internal/repository/_postgres"
	"golang/internal/usecase"
	"golang/pkg/modules"
)

func Run() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dbConfig := initPostgreConfig()
	pg := _postgres.NewPGXDialect(ctx, dbConfig)
	fmt.Println("Connected to database:", pg)

	repos := repository.NewRepositories(pg)
	userUC := usecase.NewUserUsecase(repos.UserRepository)
	userHandler := handler.NewUserHandler(userUC)

	r := mux.NewRouter()
	userHandler.RegisterRoutes(r)

	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		apiKey = "my-secret-api-key"
	}

	chain := middleware.Logger(middleware.Auth(r, apiKey))

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      chain,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Println("Starting the Server on :8080")
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func initPostgreConfig() *modules.PostgreConfig {
	return &modules.PostgreConfig{
		Host:        getEnv("POSTGRES_HOST", "localhost"),
		Port:        getEnv("POSTGRES_PORT", "5432"),
		Username:    getEnv("POSTGRES_USER", "postgres"),
		Password:    getEnv("POSTGRES_PASSWORD", "postgres"),
		DBName:      getEnv("POSTGRES_DB", "mydb"),
		SSLMode:     getEnv("POSTGRES_SSLMODE", "disable"),
		ExecTimeout: 5 * time.Second,
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
