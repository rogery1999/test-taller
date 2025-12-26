package usecases

import (
	"context"

	"github.com/rogery1999/practice-test/domain"
)

func (e *eventsUsecaseImpl) CreateEvent(ctx context.Context, event domain.Event) (domain.Event, error) {
	return e.db.CreateEvent(ctx, event)
}
