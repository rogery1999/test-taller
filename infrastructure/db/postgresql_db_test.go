package db

import (
	"context"
	"database/sql"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/rogery1999/practice-test/domain"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func setupMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock, func()) {
	sqlDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: sqlDB,
	}), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open gorm connection: %v", err)
	}

	cleanup := func() {
		sqlDB.Close()
	}

	return gormDB, mock, cleanup
}

func TestPostgresqlDB_GetEvents(t *testing.T) {
	now := time.Now()
	startTime := now.Add(24 * time.Hour)
	endTime := now.Add(25 * time.Hour)

	tests := []struct {
		name          string
		mockSetup     func(sqlmock.Sqlmock)
		expectedCount int
		expectError   bool
	}{
		{
			name: "success - multiple events",
			mockSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "title", "description", "start_time", "end_time", "created_at"}).
					AddRow("uuid-1", "Event 1", "Description 1", startTime, endTime, now).
					AddRow("uuid-2", "Event 2", "Description 2", startTime, endTime, now)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM events")).WillReturnRows(rows)
			},
			expectedCount: 2,
			expectError:   false,
		},
		{
			name: "success - empty result",
			mockSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "title", "description", "start_time", "end_time", "created_at"})
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM events")).WillReturnRows(rows)
			},
			expectedCount: 0,
			expectError:   false,
		},
		{
			name: "error - database error",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM events")).WillReturnError(sql.ErrConnDone)
			},
			expectedCount: 0,
			expectError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB, mock, cleanup := setupMockDB(t)
			defer cleanup()

			tt.mockSetup(mock)

			db := &postgresqlDB{db: gormDB}
			events, err := db.GetEvents(context.Background())

			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if len(events) != tt.expectedCount {
					t.Errorf("expected %d events, got %d", tt.expectedCount, len(events))
				}
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unfulfilled expectations: %v", err)
			}
		})
	}
}

func TestPostgresqlDB_GetEventById(t *testing.T) {
	now := time.Now()
	startTime := now.Add(24 * time.Hour)
	endTime := now.Add(25 * time.Hour)

	tests := []struct {
		name        string
		eventID     string
		mockSetup   func(sqlmock.Sqlmock)
		expectError bool
		validateFn  func(*testing.T, *domain.Event)
	}{
		{
			name:    "success - event found",
			eventID: "uuid-1",
			mockSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "title", "description", "start_time", "end_time", "created_at"}).
					AddRow("uuid-1", "Event 1", "Description 1", startTime, endTime, now)
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM events WHERE id = $1")).
					WithArgs("uuid-1").
					WillReturnRows(rows)
			},
			expectError: false,
			validateFn: func(t *testing.T, event *domain.Event) {
				if event.ID != "uuid-1" {
					t.Errorf("expected ID 'uuid-1', got '%s'", event.ID)
				}
				if event.Title != "Event 1" {
					t.Errorf("expected title 'Event 1', got '%s'", event.Title)
				}
			},
		},
		{
			name:    "success - event not found",
			eventID: "uuid-nonexistent",
			mockSetup: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "title", "description", "start_time", "end_time", "created_at"})
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM events WHERE id = $1")).
					WithArgs("uuid-nonexistent").
					WillReturnRows(rows)
			},
			expectError: false,
			validateFn: func(t *testing.T, event *domain.Event) {
				if event.ID != "" {
					t.Error("expected empty event")
				}
			},
		},
		{
			name:    "error - database error",
			eventID: "uuid-1",
			mockSetup: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(regexp.QuoteMeta("SELECT * FROM events WHERE id = $1")).
					WithArgs("uuid-1").
					WillReturnError(sql.ErrConnDone)
			},
			expectError: true,
			validateFn:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB, mock, cleanup := setupMockDB(t)
			defer cleanup()

			tt.mockSetup(mock)

			db := &postgresqlDB{db: gormDB}
			event, err := db.GetEventById(context.Background(), tt.eventID)

			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if tt.validateFn != nil {
					tt.validateFn(t, event)
				}
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("unfulfilled expectations: %v", err)
			}
		})
	}
}

func TestPostgresqlDB_CreateEvent(t *testing.T) {
	now := time.Now()
	startTime := now.Add(24 * time.Hour)
	endTime := now.Add(25 * time.Hour)

	tests := []struct {
		name        string
		event       domain.Event
		mockSetup   func(sqlmock.Sqlmock, domain.Event)
		expectError bool
	}{
		{
			name: "error - scan after exec fails",
			event: domain.Event{
				ID:          "uuid-1",
				Title:       "New Event",
				Description: "Event Description",
				StartTime:   &startTime,
				EndTime:     &endTime,
				CreatedAt:   now,
			},
			mockSetup: func(mock sqlmock.Sqlmock, event domain.Event) {
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO events (id, title, description, start_time, end_time, created_at) VALUES ($1, $2, $3, $4, $5, $6)")).
					WithArgs(event.ID, event.Title, event.Description, event.StartTime, event.EndTime, sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectError: true,
		},
		{
			name: "error - scan after exec fails with nil timestamps",
			event: domain.Event{
				ID:          "uuid-2",
				Title:       "Event Without Times",
				Description: "Description",
				StartTime:   nil,
				EndTime:     nil,
				CreatedAt:   now,
			},
			mockSetup: func(mock sqlmock.Sqlmock, event domain.Event) {
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO events (id, title, description, start_time, end_time, created_at) VALUES ($1, $2, $3, $4, $5, $6)")).
					WithArgs(event.ID, event.Title, event.Description, event.StartTime, event.EndTime, sqlmock.AnyArg()).
					WillReturnResult(sqlmock.NewResult(1, 1))
			},
			expectError: true,
		},
		{
			name: "error - database error",
			event: domain.Event{
				ID:          "uuid-3",
				Title:       "Event",
				Description: "Description",
				StartTime:   &startTime,
				EndTime:     &endTime,
				CreatedAt:   now,
			},
			mockSetup: func(mock sqlmock.Sqlmock, event domain.Event) {
				mock.ExpectExec(regexp.QuoteMeta("INSERT INTO events (id, title, description, start_time, end_time, created_at) VALUES ($1, $2, $3, $4, $5, $6)")).
					WithArgs(event.ID, event.Title, event.Description, event.StartTime, event.EndTime, sqlmock.AnyArg()).
					WillReturnError(sql.ErrConnDone)
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gormDB, mock, cleanup := setupMockDB(t)
			defer cleanup()

			tt.mockSetup(mock, tt.event)

			db := &postgresqlDB{db: gormDB}
			result, err := db.CreateEvent(context.Background(), tt.event)

			if tt.expectError {
				if err == nil {
					t.Error("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if result.ID != tt.event.ID {
					t.Errorf("expected ID '%s', got '%s'", tt.event.ID, result.ID)
				}
				if err := mock.ExpectationsWereMet(); err != nil {
					t.Errorf("unfulfilled expectations: %v", err)
				}
			}
		})
	}
}
