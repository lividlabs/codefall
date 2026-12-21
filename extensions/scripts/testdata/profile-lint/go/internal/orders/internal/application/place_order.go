// Package application holds the orders component's use cases and the interfaces they need. It
// imports its own domain package and a shared domain module, which ADR-GO-02 allows.
package application

import (
	"context"

	"example.com/fixture/internal/orders/internal/domain"
	"example.com/fixture/internal/shared/domain/identity"
)

// OrderRepository stores orders.
type OrderRepository interface {
	Save(ctx context.Context, order domain.Order) error
}

// PlaceOrder places one order.
type PlaceOrder struct {
	orders OrderRepository
}

// NewPlaceOrder returns the use case over a repository.
func NewPlaceOrder(orders OrderRepository) PlaceOrder {
	return PlaceOrder{orders: orders}
}

// Run places an order for its owner.
func (u PlaceOrder) Run(ctx context.Context, id string, owner identity.UserID) error {
	order, err := domain.NewOrder(id, owner)
	if err != nil {
		return err
	}
	return u.orders.Save(ctx, order)
}
