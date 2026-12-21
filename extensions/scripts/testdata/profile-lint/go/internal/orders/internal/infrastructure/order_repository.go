// Package infrastructure holds the orders component's gateways. It imports database/sql, which
// ADR-GO-02 allows here and denies in the inner rings.
package infrastructure

import (
	"context"
	"database/sql"

	"example.com/fixture/internal/orders/internal/application"
	"example.com/fixture/internal/orders/internal/domain"
	"example.com/fixture/internal/orders/internal/infrastructure/clock"
)

// SQLOrderRepository stores orders in a SQL database.
type SQLOrderRepository struct {
	db *sql.DB
}

// NewSQLOrderRepository returns the repository as the interface the use case declares.
func NewSQLOrderRepository(db *sql.DB) application.OrderRepository {
	return SQLOrderRepository{db: db}
}

// Save writes one order.
func (r SQLOrderRepository) Save(ctx context.Context, order domain.Order) error {
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO orders (id, owner, placed_at) VALUES ($1, $2, $3)",
		order.ID, string(order.Owner), clock.Now())
	return err
}
