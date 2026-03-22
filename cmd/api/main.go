package main

import (
	"log"

	"github.com/joho/godotenv"

	"github.com/selamet/vocabkit-api/db"
	"github.com/selamet/vocabkit-api/internal/config"
	"github.com/selamet/vocabkit-api/internal/server"
	"github.com/selamet/vocabkit-api/internal/service"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, reading from environment")
	}

	cfg := config.Load()

	gdb, err := db.Connect(cfg.DBURL)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}

	srv := server.New(cfg, server.Deps{
		UserSvc:    service.NewUserService(gdb),
		ProfileSvc: service.NewProfileService(gdb),
	})

	log.Printf("starting server on port %s", cfg.Port)

	if err := srv.Run(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
