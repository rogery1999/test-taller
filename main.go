package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rogery1999/practice-test/handlers"
	"github.com/rogery1999/practice-test/infrastructure/db"
	"github.com/rogery1999/practice-test/infrastructure/server"
	"github.com/rogery1999/practice-test/usecases"
)

const shutdownTimeout = 5 * time.Second

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		os.Kill,
		syscall.SIGTERM,
	)

	defer stop()

	dbInstance := db.NewDatabase()
	usecasesInstance := usecases.NewEventsUsecase(dbInstance)
	handler := handlers.NewHandler(usecasesInstance)
	app := server.NewServer()

	// TODO: instantiate the handler with the database

	go func() {
		if err := app.Run(":8080", handler); err != nil {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := app.Shutdown(ctx); err != nil {
		log.Fatal(err)
		return
	}

	log.Println("Server stopped")
}
