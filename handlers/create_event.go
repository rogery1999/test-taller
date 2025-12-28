package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rogery1999/practice-test/domain"
	"github.com/rogery1999/practice-test/handlers/dtos"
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

	if err := dto.Validate(); err != nil {
		return domain.Event{}, domain.NewAppError(err.Error(), http.StatusBadRequest)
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
