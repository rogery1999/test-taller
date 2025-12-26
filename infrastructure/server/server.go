package server

import (
	"context"

	"github.com/rogery1999/practice-test/handlers"
)

type Server interface {
	Run(addr string, handler handlers.Handler) error
	Shutdown(ctx context.Context) error
}

func NewServer() Server {
	return NewGinServer()
}
