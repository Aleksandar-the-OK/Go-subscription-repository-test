package main

import (
	"log"
	"net/http"

	"sub_service/internal/config"
	myhttp "sub_service/internal/http"
	"sub_service/internal/repository"
	"sub_service/logging"

	//Rrequred for swagger
	_ "sub_service/docs"

	"github.com/joho/godotenv"
)

// @title Subscription Service API
// @version 1.0
// @description API for managing user subscriptions
// @host localhost:8080
// @BasePath /
func main() {
	// Load .env file if present
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	cfg := config.Load()

	//uncommnet to run locally otherwise run using docker
	//cfg.DBHost = "localhost"

	//connect to db
	db, err := repository.Connect(
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBSSLMode,
	)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	log.Println("database connection successful")

	//Create router
	router := myhttp.NewRouter(db)

	//Build server address
	addr := cfg.ServerHost + ":" + cfg.ServerPort

	logging.Logger.Info("starting server", "address", addr, "env", cfg.Env)

	//Start HTTP server
	if err := http.ListenAndServe(addr, router); err != nil {
		logging.Logger.Error("server failed", "error", err)
	}
}
