package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rogery1999/practice-test/usecases"
)

type Handler interface {
	GetEvents(c *gin.Context)
	GetEventById(c *gin.Context)
	CreateEvent(c *gin.Context)
}

type handlerImpl struct {
	usecases usecases.EventsUsecase
}

func NewHandler(uc usecases.EventsUsecase) Handler {
	return &handlerImpl{
		usecases: uc,
	}
}

func (h *handlerImpl) handleError(c *gin.Context, err any) {
	if err != nil {
		return
	}

	// TODO: handle custom error

	rawErr, ok := err.(error)
	if ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": rawErr.Error(),
		})

		return
	}
}
