package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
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

	err = h.usecases.CreateEvent(ctx, eventReq)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Event created successfully",
	})
}

func parseCreateEventPayload(c *gin.Context) (domain.Event, error) {
	var dto dtos.CreateEventDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		return domain.Event{}, err
	}

	return domain.Event{
		Title:       dto.Title,
		Description: dto.Description,
		StartTime:   dto.StartTime,
		EndTime:     dto.EndTime,
		CreatedAt:   time.Now(),
	}, nil
}
