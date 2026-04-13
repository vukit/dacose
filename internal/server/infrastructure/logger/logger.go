package logger

import (
	"io"
	"net/http"

	"github.com/rs/zerolog"
)

type logger struct {
	logger zerolog.Logger
}

func NewLogger(w io.Writer) *logger {
	r := &logger{}
	r.logger = zerolog.New(w).With().Timestamp().Logger()

	return r
}

func (r *logger) Fatal(message string, req *http.Request) {
	logger := r.logger.Fatal()

	if req != nil {
		logger.Interface("client", req.RemoteAddr).Interface("username", getUsername(req)).Interface("request", req.Method+" "+req.RequestURI)
	}

	logger.Interface("message", message).Send()
}

func (r *logger) Panic(message string, req *http.Request) {
	logger := r.logger.Panic()

	if req != nil {
		logger.Interface("client", req.RemoteAddr).Interface("username", getUsername(req)).Interface("request", req.Method+" "+req.RequestURI)
	}

	logger.Interface("message", message).Send()
}

func (r *logger) Warning(message string, req *http.Request) {
	logger := r.logger.Warn()

	if req != nil {
		logger.Interface("client", req.RemoteAddr).Interface("username", getUsername(req)).Interface("request", req.Method+" "+req.RequestURI)
	}

	logger.Interface("message", message).Send()
}

func (r *logger) Info(message string, req *http.Request) {
	logger := r.logger.Info()

	if req != nil {
		logger.Interface("client", req.RemoteAddr).Interface("username", getUsername(req)).Interface("request", req.Method+" "+req.RequestURI)
	}

	logger.Interface("message", message).Send()
}

func getUsername(request *http.Request) string {
	username, _, ok := request.BasicAuth()
	if !ok {
		username = "unknown"
	}

	return username
}
