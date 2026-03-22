package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	achieveSvc := service.NewAchievementService(gdb)

	srv := server.New(cfg, server.Deps{
		UserSvc:    service.NewUserService(gdb),
		ProfileSvc: service.NewProfileService(gdb),
		DeckSvc:    service.NewDeckService(gdb),
		CardSvc:    service.NewCardService(gdb),
		SessionSvc: service.NewSessionService(gdb, achieveSvc),
		AchieveSvc: achieveSvc,
	})

	go func() {
		log.Printf("starting server on port %s", cfg.Port)
		if err := srv.Run(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}
	log.Println("server stopped")
}
