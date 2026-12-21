// Package presentation holds the orders component's HTTP handlers. It imports net/http and a
// shared presentation module, which ADR-GO-02 allows here and denies in the inner rings.
package presentation

import (
	"net/http"

	"example.com/fixture/internal/orders/internal/application"
	"example.com/fixture/internal/shared/domain/identity"
	"example.com/fixture/internal/shared/presentation/httpx"
)

// PlaceOrderHandler places the order a request names.
func PlaceOrderHandler(placeOrder application.PlaceOrder) http.Handler {
	return httpx.Handle(func(w http.ResponseWriter, r *http.Request) error {
		owner := identity.UserID(r.Header.Get("X-User"))
		if err := placeOrder.Run(r.Context(), r.PathValue("id"), owner); err != nil {
			return err
		}
		w.WriteHeader(http.StatusCreated)
		return nil
	})
}
