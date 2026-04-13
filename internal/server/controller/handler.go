package controller

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/gorilla/websocket"

	"github.com/vukit/dacose/internal/server/controller/helpers"
)

type Handler struct {
	mLogger Logger
	useCase UseCase
}

func NewHandler(mLogger Logger, useCase UseCase) Handler {
	return Handler{
		useCase: useCase,
		mLogger: mLogger,
	}
}

func (h *Handler) HTTP(ctx context.Context) func(w http.ResponseWriter, r *http.Request) {
	return func(resp http.ResponseWriter, req *http.Request) {
		defer fmt.Fprint(resp, "{}")

		resp.Header().Set("Content-Type", "application/json; charset=utf-8")

		payload, err := io.ReadAll(req.Body)
		if err != nil {
			h.mLogger.Warning(err.Error(), req)

			return
		}

		err = h.useCase.StoreData(ctx, helpers.GetUsername(req), payload)
		if err != nil {
			h.mLogger.Warning(err.Error(), req)

			return
		}
	}
}

func (h *Handler) WS(ctx context.Context) func(w http.ResponseWriter, r *http.Request) {
	return func(resp http.ResponseWriter, req *http.Request) {
		username := helpers.GetUsername(req)

		upgrader := websocket.Upgrader{}

		conn, err := upgrader.Upgrade(resp, req, nil)
		if err != nil {
			return
		}

		wsContext, wsCancel := context.WithCancel(ctx)

		stopper := func() {
			<-wsContext.Done()

			if conn != nil {
				conn.Close()
			}
		}
		go stopper()

		for {
			_, payload, err := conn.ReadMessage()

			fmt.Println(string(payload))

			if err != nil {
				break
			}

			err = h.useCase.StoreData(ctx, username, payload)
			if err != nil {
				h.mLogger.Warning(err.Error(), req)

				continue
			}
		}

		wsCancel()
	}
}
