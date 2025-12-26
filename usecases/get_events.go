package usecases

import (
	"context"

	"github.com/rogery1999/practice-test/domain"
)

func (e *eventsUsecaseImpl) GetEvents(ctx context.Context) ([]domain.Event, error) {
	return e.db.GetEvents(ctx)
}
