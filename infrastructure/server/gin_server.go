package server

import (
	"context"
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/rogery1999/practice-test/handlers"
)

type GinServer struct {
	engine *gin.Engine
}

func NewGinServer() *GinServer {
	return &GinServer{
		engine: gin.Default(),
	}
}

func (s *GinServer) setRoutes(handler handlers.Handler) {
	apiGroup := s.engine.Group("/api/v1")

	eventsGroup := apiGroup.Group("/events")

	eventsGroup.GET("/", handler.GetEvents)
	eventsGroup.POST("/", handler.CreateEvent)
	eventsGroup.GET("/:id", handler.GetEventById)
}

func (s *GinServer) Run(addr string, handler handlers.Handler) error {
	s.setRoutes(handler)
	return s.engine.Run(addr)
}

func (s *GinServer) Shutdown(ctx context.Context) error {
	fmt.Println("Shutting down server")
	return nil
}
