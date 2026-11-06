package courier

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"bostalite/internal/orders"
)

var (
	ErrWrongState     = errors.New("order is not in a state that allows this action")
	ErrUnknownCourier = errors.New("courier not found")
	ErrOrderClosed    = errors.New("delivered or cancelled orders cannot be reassigned")
)

type store struct {
	db *pgxpool.Pool
}

func (s store) assignedTo(ctx context.Context, courierID int64) ([]orders.Order, error) {
	rows, err := s.db.Query(ctx, orders.SelectSQL+`
		WHERE o.courier_id = $1
		ORDER BY o.status IN ('delivered', 'cancelled'), o.delivery_date, o.created_at DESC`, courierID)
	if err != nil {
		return nil, err
	}
	return orders.CollectOrders(rows)
}

func lockOwn(ctx context.Context, tx pgx.Tx, orderID, courierID int64) (status, courierName string, err error) {
	err = tx.QueryRow(ctx, `
		SELECT o.status, u.name
		FROM orders o JOIN users u ON u.id = o.courier_id
		WHERE o.id = $1 AND o.courier_id = $2
		FOR UPDATE OF o`, orderID, courierID).Scan(&status, &courierName)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", orders.ErrNotFound
	}
	return status, courierName, err
}

func (s store) accept(ctx context.Context, orderID, courierID int64) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		status, name, err := lockOwn(ctx, tx, orderID, courierID)
		if err != nil {
			return err
		}
		if status != orders.StatusAssigned {
			return ErrWrongState
		}
		if _, err := tx.Exec(ctx,
			`UPDATE orders SET status = 'accepted', updated_at = now() WHERE id = $1`, orderID); err != nil {
			return err
		}
		return orders.RecordStatus(ctx, tx, orderID, orders.StatusAccepted, courierID, "Accepted by "+name)
	})
}

func (s store) decline(ctx context.Context, orderID, courierID int64) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		status, name, err := lockOwn(ctx, tx, orderID, courierID)
		if err != nil {
			return err
		}
		if status != orders.StatusAssigned {
			return ErrWrongState
		}
		if _, err := tx.Exec(ctx,
			`UPDATE orders SET status = 'pending', courier_id = NULL, updated_at = now() WHERE id = $1`,
			orderID); err != nil {
			return err
		}
		return orders.RecordStatus(ctx, tx, orderID, orders.StatusPending, courierID, "Declined by "+name)
	})
}

func (s store) advance(ctx context.Context, orderID, courierID int64, next string) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		status, _, err := lockOwn(ctx, tx, orderID, courierID)
		if err != nil {
			return err
		}
		if status != previousStatus[next] {
			return fmt.Errorf("%w: cannot move from %s to %s", ErrWrongState, status, next)
		}
		if _, err := tx.Exec(ctx,
			`UPDATE orders SET status = $2, updated_at = now() WHERE id = $1`, orderID, next); err != nil {
			return err
		}
		return orders.RecordStatus(ctx, tx, orderID, next, courierID, statusNotes[next])
	})
}

func (s store) activeOrders(ctx context.Context) ([]orders.Order, error) {
	rows, err := s.db.Query(ctx, orders.SelectSQL+`
		WHERE o.status NOT IN ('delivered', 'cancelled')
		ORDER BY o.courier_id IS NOT NULL, c.name, o.created_at DESC`)
	if err != nil {
		return nil, err
	}
	return orders.CollectOrders(rows)
}

func (s store) reassign(ctx context.Context, orderID, courierID, adminID int64) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var courierName string
		err := tx.QueryRow(ctx,
			`SELECT name FROM users WHERE id = $1 AND role = 'courier'`, courierID).Scan(&courierName)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUnknownCourier
		}
		if err != nil {
			return err
		}
		var status string
		err = tx.QueryRow(ctx, `SELECT status FROM orders WHERE id = $1 FOR UPDATE`, orderID).Scan(&status)
		if errors.Is(err, pgx.ErrNoRows) {
			return orders.ErrNotFound
		}
		if err != nil {
			return err
		}
		if orders.IsFinal(status) {
			return ErrOrderClosed
		}
		if status == orders.StatusPending || status == orders.StatusAccepted {
			status = orders.StatusAssigned
		}
		if _, err := tx.Exec(ctx,
			`UPDATE orders SET courier_id = $2, status = $3, updated_at = now() WHERE id = $1`,
			orderID, courierID, status); err != nil {
			return err
		}
		return orders.RecordStatus(ctx, tx, orderID, status, adminID, "Assigned to "+courierName+" by admin")
	})
}
