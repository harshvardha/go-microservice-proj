package order

import (
	"context"
	"time"

	"github.com/segmentio/ksuid"
)

type Service interface {
	PostOrder(ctx context.Context, accountID string, products []OrderedProduct) (*Order, error)
	GetOrderForAccount(ctx context.Context, accountID string) ([]Order, error)
}

type Order struct {
	ID         string           `json:"id"`
	CreatedAt  time.Time        `json:"created_at"`
	TotalPrice float64          `json:"total_price"`
	AccountID  string           `json:"account_id"`
	Products   []OrderedProduct `json:"products"`
}

type OrderedProduct struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Quantity    uint32  `json:"quantity"`
}

type orderService struct {
	repository Repository
}

func NewOrderService(r Repository) Service {
	return &orderService{repository: r}
}

func (os *orderService) PostOrder(ctx context.Context, accountID string, products []OrderedProduct) (*Order, error) {
	order := Order{
		ID:        ksuid.New().String(),
		CreatedAt: time.Now().UTC(),
		AccountID: accountID,
		Products:  products,
	}
	order.TotalPrice = 0.0
	for _, p := range products {
		order.TotalPrice += p.Price * float64(p.Quantity)
	}
	err := os.repository.PutOrder(ctx, order)
	if err != nil {
		return nil, err
	}

	return &order, nil
}

func (os *orderService) GetOrderForAccount(ctx context.Context, accountID string) ([]Order, error) {
	return os.repository.GetOrdersForAccount(ctx, accountID)
}
