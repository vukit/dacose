package usecase

import (
	"bytes"
	"context"
	"encoding/json"

	"github.com/vukit/dacose/internal/server/entity"
)

type Storage interface {
	StoreData(ctx context.Context, data *entity.Data) error
}

type useCase struct {
	s Storage
}

func New(s Storage) *useCase {
	return &useCase{s}
}

func (uc *useCase) StoreData(ctx context.Context, username string, payload []byte) error {
	data := &entity.Data{Username: username, Payload: payload}

	decoder := json.NewDecoder(bytes.NewBuffer(payload))

	err := decoder.Decode(data)
	if err != nil {
		return err
	}

	return uc.s.StoreData(ctx, data)
}
