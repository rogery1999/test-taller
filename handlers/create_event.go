package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rogery1999/practice-test/domain"
	"github.com/rogery1999/practice-test/handlers/dtos"
)

const (
	maxTitleLength = 100
)

func (h *handlerImpl) CreateEvent(c *gin.Context) {
	ctx := c.Request.Context()

	eventReq, err := parseCreateEventPayload(c)
	if err != nil {
		h.handleError(c, err)
		return
	}

	event, err := h.usecases.CreateEvent(ctx, eventReq)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, event)
}

func parseCreateEventPayload(c *gin.Context) (domain.Event, error) {
	var dto dtos.CreateEventDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		return domain.Event{}, err
	}

	if dto.Title == "" {
		return domain.Event{}, errors.New("title is required")
	}

	if len(dto.Title) > maxTitleLength {
		return domain.Event{}, domain.NewAppError(fmt.Sprintf("title must be less than or equal to %d characters", maxTitleLength), http.StatusBadRequest)
	}

	if dto.StartTime == nil {
		return domain.Event{}, domain.NewAppError("start time is required", http.StatusBadRequest)
	}

	if dto.EndTime == nil {
		return domain.Event{}, domain.NewAppError("end time is required", http.StatusBadRequest)
	}

	if dto.StartTime.After(*dto.EndTime) {
		return domain.Event{}, domain.NewAppError("start time must be before end time", http.StatusBadRequest)
	}

	return domain.Event{
		ID:          uuid.New().String(),
		Title:       dto.Title,
		Description: dto.Description,
		StartTime:   dto.StartTime,
		EndTime:     dto.EndTime,
		CreatedAt:   time.Now(),
	}, nil
}
