package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/rogery1999/practice-test/domain"
)

func (h *handlerImpl) GetEventById(c *gin.Context) {
	ctx := c.Request.Context()

	id, err := parseEventId(c)
	if err != nil {
		h.handleError(c, err)
		return
	}

	event, err := h.usecases.GetEventById(ctx, id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	if event == nil {
		h.handleError(c, domain.NewAppError("event not found", http.StatusNotFound))
		return
	}

	c.JSON(http.StatusOK, event)
}

func parseEventId(c *gin.Context) (string, error) {
	id := c.Param("id")
	if id == "" {
		return "", domain.NewAppError("id is required", http.StatusBadRequest)
	}
	if _, err := uuid.Parse(id); err != nil {
		return "", domain.NewAppError("invalid id", http.StatusBadRequest)
	}

	return id, nil
}
