package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rogery1999/practice-test/domain"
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

	appErr, ok := err.(*domain.AppError)
	if ok {
		msg := gin.H{
			"error": appErr.Message,
		}

		if appErr.Cause != nil {
			msg["cause"] = appErr.Cause.Error()
		}

		c.JSON(appErr.StatusCode(), msg)
		return
	}

	rawErr, ok := err.(error)
	if ok {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": rawErr.Error(),
		})

		return
	}
}
