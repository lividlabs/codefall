// Package orders is the component's facade: its exported identifiers are the component's whole
// public API.
package orders

import (
	"database/sql"
	"net/http"

	"example.com/fixture/internal/orders/internal/application"
	"example.com/fixture/internal/orders/internal/infrastructure"
	"example.com/fixture/internal/orders/internal/presentation"
)

// Handler returns the component's HTTP handler over a database.
func Handler(db *sql.DB) http.Handler {
	return presentation.PlaceOrderHandler(
		application.NewPlaceOrder(infrastructure.NewSQLOrderRepository(db)))
}
