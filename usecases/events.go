package usecases

import (
	"context"

	"github.com/rogery1999/practice-test/domain"
	"github.com/rogery1999/practice-test/infrastructure/db"
)

type EventsUsecase interface {
	GetEvents(ctx context.Context) ([]domain.Event, error)
	GetEventById(ctx context.Context, id string) (*domain.Event, error)
	CreateEvent(ctx context.Context, event domain.Event) (domain.Event, error)
}

type eventsUsecaseImpl struct {
	db db.Database
}

func NewEventsUsecase(database db.Database) EventsUsecase {
	return &eventsUsecaseImpl{
		db: database,
	}
}
