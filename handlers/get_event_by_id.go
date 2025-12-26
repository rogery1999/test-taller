package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *handlerImpl) GetEventById(c *gin.Context) {
	ctx := c.Request.Context()

	id := c.Param("id")

	event, err := h.usecases.GetEventById(ctx, id)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, event)
}
