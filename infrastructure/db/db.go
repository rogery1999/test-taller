package db

import (
	"context"

	"github.com/rogery1999/practice-test/domain"
)

type Database interface {
	GetEvents(ctx context.Context) ([]domain.Event, error)
	GetEventById(ctx context.Context, id string) (*domain.Event, error)
	CreateEvent(ctx context.Context, event domain.Event) (domain.Event, error)
}

func NewDatabase() Database {
	return NewPostgresqlDB()
}
