package controller

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/vukit/dacose/internal/server/controller/middlewares"
)

const (
	compressLevel = 5
)

type UseCase interface {
	StoreData(ctx context.Context, username string, payload []byte) error
}

type Config interface {
	GetUsers() (users map[string]string)
	GetServerProtocol() string
}

type Logger interface {
	Fatal(message string, req *http.Request)
	Panic(message string, req *http.Request)
	Warning(message string, req *http.Request)
	Info(message string, req *http.Request)
}

func NewRouter(ctx context.Context, mConfig Config, mLogger Logger, useCase UseCase) (router chi.Router) {
	router = chi.NewRouter()

	router.Use(middleware.Compress(compressLevel))

	handler := NewHandler(mLogger, useCase)

	router.Group(func(router chi.Router) {
		router.Use(middlewares.BasicAuth("Data Collector Server private area", mConfig.GetUsers()))

		switch mConfig.GetServerProtocol() {
		case "http", "https":
			router.Post("/", handler.HTTP(ctx))
		case "ws", "wss":
			router.Get("/", handler.WS(ctx))
		}
	})

	return router
}
