package controller_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/vukit/dacose/internal/server/controller"
	"github.com/vukit/dacose/internal/server/controller/mocks"
)

func TestHandler_HTTP(t *testing.T) {
	type mockBehavior func(mU *mocks.MockUseCase, mL *mocks.MockLogger)

	tests := []struct {
		name           string
		requestBody    []byte
		mockBehavior   mockBehavior
		expectedStatus int
		expectedBody   string
	}{
		{
			name:        "Success",
			requestBody: []byte(`{"uuid":"D3814822-EAF4-409E-B503-EB3309F5DAE5","task":"task 1","timestamp":1659850901052,"sensors":[{"name":"Light","value0":"87.0 lux"}]}`),
			mockBehavior: func(mU *mocks.MockUseCase, mL *mocks.MockLogger) {
				mU.On("StoreData", mock.Anything, mock.Anything, []byte(`{"uuid":"D3814822-EAF4-409E-B503-EB3309F5DAE5","task":"task 1","timestamp":1659850901052,"sensors":[{"name":"Light","value0":"87.0 lux"}]}`)).
					Return(nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   "{}",
		},
		{
			name:        "UseCase Error",
			requestBody: []byte(`{"data":"bad"}`),
			mockBehavior: func(mU *mocks.MockUseCase, mL *mocks.MockLogger) {
				err := errors.New("error")
				mU.On("StoreData", mock.Anything, mock.Anything, mock.Anything).
					Return(err)
				mL.On("Warning", err.Error(), mock.Anything).Return()
			},
			expectedStatus: http.StatusOK,
			expectedBody:   "{}",
		},
		{
			name:        "Empty Body",
			requestBody: []byte(nil),
			mockBehavior: func(mU *mocks.MockUseCase, mL *mocks.MockLogger) {
				mU.On("StoreData", mock.Anything, mock.Anything, []byte{}).
					Return(nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   "{}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mU := mocks.NewMockUseCase(t)
			mL := mocks.NewMockLogger(t)
			tt.mockBehavior(mU, mL)

			h := controller.NewHandler(mL, mU)
			handlerFunc := h.HTTP(context.Background())

			req := httptest.NewRequest(http.MethodPost, "/", bytes.NewBuffer(tt.requestBody))
			rec := httptest.NewRecorder()

			handlerFunc(rec, req)

			assert.Equal(t, tt.expectedStatus, rec.Code)
			assert.Equal(t, tt.expectedBody, rec.Body.String())
			assert.Equal(t, "application/json; charset=utf-8", rec.Header().Get("Content-Type"))

			mU.AssertExpectations(t)
			mL.AssertExpectations(t)
		})
	}
}

func TestHandler_WS(t *testing.T) {
	tests := []struct {
		name         string
		messages     []string
		mockBehavior func(mU *mocks.MockUseCase, mL *mocks.MockLogger)
	}{
		{
			name:     "Success: send two messages",
			messages: []string{`{"uuid":"D3814822-EAF4-409E-B503-EB3309F5DAE5","task":"task 1","timestamp":1659850901052,"sensors":[{"name":"Light","value0":"87.0 lux"}]}`},
			mockBehavior: func(mU *mocks.MockUseCase, mL *mocks.MockLogger) {
				mU.On("StoreData", mock.Anything, mock.Anything, []byte(`{"uuid":"D3814822-EAF4-409E-B503-EB3309F5DAE5","task":"task 1","timestamp":1659850901052,"sensors":[{"name":"Light","value0":"87.0 lux"}]}`)).Return(nil)
			},
		},
		{
			name:     "UseCase Error: should log warning",
			messages: []string{"bad_msg"},
			mockBehavior: func(mU *mocks.MockUseCase, mL *mocks.MockLogger) {
				mU.On("StoreData", mock.Anything, mock.Anything, []byte("bad_msg")).
					Return(assert.AnError)
				mL.On("Warning", assert.AnError.Error(), mock.Anything).Return()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mU := mocks.NewMockUseCase(t)
			mL := mocks.NewMockLogger(t)
			tt.mockBehavior(mU, mL)

			h := controller.NewHandler(mL, mU)

			server := httptest.NewServer(http.HandlerFunc(h.WS(context.Background())))
			defer server.Close()

			url := "ws" + strings.TrimPrefix(server.URL, "http")
			ws, _, err := websocket.DefaultDialer.Dial(url, nil)
			if err != nil {
				t.Fatalf("failed to dial: %v", err)
			}
			defer ws.Close()

			for _, msg := range tt.messages {
				err := ws.WriteMessage(websocket.TextMessage, []byte(msg))
				assert.NoError(t, err)
			}

			time.Sleep(50 * time.Millisecond)

			mU.AssertExpectations(t)
			mL.AssertExpectations(t)
		})
	}
}
