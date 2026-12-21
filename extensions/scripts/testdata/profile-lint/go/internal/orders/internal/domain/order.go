// Package domain holds the orders component's entities. It imports the standard library and a
// shared domain module, which ADR-GO-02 allows.
package domain

import (
	"errors"

	"example.com/fixture/internal/shared/domain/identity"
)

// ErrNoOwner is returned for an order nobody placed.
var ErrNoOwner = errors.New("an order needs an owner")

// Order is one order and who placed it.
type Order struct {
	ID    string
	Owner identity.UserID
}

// NewOrder returns an order for its owner.
func NewOrder(id string, owner identity.UserID) (Order, error) {
	if owner == "" {
		return Order{}, ErrNoOwner
	}
	return Order{ID: id, Owner: owner}, nil
}
