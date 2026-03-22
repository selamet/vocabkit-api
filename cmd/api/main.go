package main

import (
	"log"

	"github.com/joho/godotenv"
	"github.com/selamet/vocabkit-api/internal/config"
	"github.com/selamet/vocabkit-api/internal/server"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, reading from environment")
	}

	cfg := config.Load()

	srv := server.New(cfg)

	log.Printf("starting server on port %s", cfg.Port)

	if err := srv.Run(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
