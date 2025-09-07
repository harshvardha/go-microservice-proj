package account

import (
	"context"

	"github.com/segmentio/ksuid"
)

type Service interface {
	PostAccount(ctx context.Context, name string) (*Account, error)
	GetAccount(ctx context.Context, id string) (*Account, error)
	GetAccounts(ctx context.Context, skip uint64, take uint64) ([]Account, error)
}

type Account struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type accountService struct {
	repository Repository
}

func NewService(repo Repository) Service {
	return &accountService{repository: repo}
}

func (ac *accountService) PostAccount(ctx context.Context, name string) (*Account, error) {
	a := Account{
		Name: name,
		ID:   ksuid.New().String(),
	}
	if err := ac.repository.PutAccount(ctx, a); err != nil {
		return nil, err
	}

	return &a, nil
}

func (ac *accountService) GetAccount(ctx context.Context, id string) (*Account, error) {
	return ac.repository.GetAccountByID(ctx, id)
}

func (ac *accountService) GetAccounts(ctx context.Context, skip uint64, take uint64) ([]Account, error) {
	if take > 100 || (skip == 0 && take == 0) {
		take = 100
	}

	return ac.repository.ListAccounts(ctx, skip, take)
}
