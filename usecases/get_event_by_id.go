package usecases

import (
	"context"

	"github.com/rogery1999/practice-test/domain"
)

func (e *eventsUsecaseImpl) GetEventById(ctx context.Context, id string) (*domain.Event, error) {
	return e.db.GetEventById(ctx, id)
}
