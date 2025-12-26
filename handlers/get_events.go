package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *handlerImpl) GetEvents(c *gin.Context) {
	ctx := c.Request.Context()

	events, err := h.usecases.GetEvents(ctx)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, events)
}
