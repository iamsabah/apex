package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/yousifsabah0/apex/internal/api"
	"github.com/yousifsabah0/apex/internal/database"
	"github.com/yousifsabah0/apex/internal/engine"
	"github.com/yousifsabah0/apex/internal/queue"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	store, err := database.Open(ctx, "postgres://postgres:postgres@localhost:5432/apex?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	rc, err := queue.NewRedisClient(ctx, ":6379", "redis")
	if err != nil {
		log.Fatal(err)
	}
	defer rc.Close()

	engine := engine.NewEngine(store, rc)
	go engine.Start(ctx)
	go engine.StartReceiver(ctx)

	api := api.NewAPI(store, rc)
	go func() {
		log.Println("Starting API on :8080")
		if err := api.Listen(":8080"); err != nil {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
}
