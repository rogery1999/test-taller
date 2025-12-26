package db

import (
	"context"

	"github.com/rogery1999/practice-test/domain"
	"gorm.io/gorm"
)

type postgresqlDB struct {
	db *gorm.DB
}

func NewPostgresqlDB() Database {
	return &postgresqlDB{}
}

func (p *postgresqlDB) GetEvents(ctx context.Context) ([]domain.Event, error) {
	query := "SELECT * FROM events"

	var events []domain.Event

	result := p.db.WithContext(ctx).
		Raw(query).
		Scan(&events)

	return events, result.Error
}

func (p *postgresqlDB) GetEventById(ctx context.Context, id string) (*domain.Event, error) {
	query := "SELECT * FROM events WHERE id = ?"

	var event domain.Event

	result := p.db.WithContext(ctx).
		Raw(query, id).
		Scan(&event)

	return &event, result.Error
}

func (p *postgresqlDB) CreateEvent(ctx context.Context, event domain.Event) (domain.Event, error) {
	query := "INSERT INTO events (id, title, description, start_time, end_time, created_at) VALUES (?, ?, ?, ?, ?, ?)"
	result := p.db.WithContext(ctx).
		Exec(query, event.ID, event.Title, event.Description, event.StartTime, event.EndTime, event.CreatedAt).
		Scan(&event)

	return event, result.Error
}
