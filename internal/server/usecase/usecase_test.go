package usecase_test

import (
	"context"
	"io"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/vukit/dacose/internal/server/usecase"
	"github.com/vukit/dacose/internal/server/usecase/mocks"
)

type test struct {
	name     string
	username string
	payload  []byte
	err      error
}

func TestStoreData(t *testing.T) {
	t.Parallel()

	mockStorage := mocks.NewMockStorage(t)
	mockStorage.On("StoreData", context.Background(), mock.Anything).Return(nil)

	usecase := usecase.New(mockStorage)

	tests := []test{
		{
			name:     "case 1",
			username: "DataCollector",
			payload:  []byte(``),
			err:      io.EOF,
		},
		{
			name:     "case 2",
			username: "DataCollector",
			payload:  []byte(`{"uuid":"D3814822-EAF4-409E-B503-EB3309F5DAE5","task":"task 1","timestamp":1659850901052,"sensors":[{"name":"Light","value0":"87.0 lux"}]}`),
			err:      nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := usecase.StoreData(context.Background(), tc.username, tc.payload)
			require.ErrorIs(t, err, tc.err)
		})
	}
}
