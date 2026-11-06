package orders

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotCancellable = errors.New("only pending or assigned orders can be cancelled")
	ErrNeedsCourier   = errors.New("assign a courier before moving the order to this status")
)

type HistoryEntry struct {
	Status        string    `json:"status"`
	Note          string    `json:"note"`
	ChangedByName *string   `json:"changed_by_name"`
	CreatedAt     time.Time `json:"created_at"`
}

type store struct {
	db *pgxpool.Pool
}

func (s store) create(ctx context.Context, userID int64, in createInput) (Order, error) {
	var id int64
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			INSERT INTO orders (user_id, pickup_address, dropoff_address, recipient_name, recipient_phone,
			                    package_description, package_weight_kg, delivery_fee, delivery_date, delivery_time_slot)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING id`,
			userID, in.PickupAddress, in.DropoffAddress, in.RecipientName, in.RecipientPhone,
			in.PackageDescription, *in.PackageWeightKg, *in.DeliveryFee, in.DeliveryDate, in.DeliveryTimeSlot,
		).Scan(&id); err != nil {
			return err
		}
		if err := RecordStatus(ctx, tx, id, StatusPending, userID, "Order created"); err != nil {
			return err
		}
		courierID, courierName, ok, err := leastBusyCourier(ctx, tx)
		if err != nil || !ok {
			return err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE orders SET courier_id = $2, status = 'assigned', updated_at = now() WHERE id = $1`,
			id, courierID); err != nil {
			return err
		}
		return RecordStatus(ctx, tx, id, StatusAssigned, userID, "Auto-assigned to "+courierName)
	})
	if err != nil {
		return Order{}, err
	}
	return s.byID(ctx, id)
}

func (s store) byID(ctx context.Context, id int64) (Order, error) {
	return ScanOrder(s.db.QueryRow(ctx, SelectSQL+` WHERE o.id = $1`, id))
}

func (s store) byUser(ctx context.Context, userID int64) ([]Order, error) {
	rows, err := s.db.Query(ctx, SelectSQL+` WHERE o.user_id = $1 ORDER BY o.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	return CollectOrders(rows)
}

func (s store) all(ctx context.Context, status string) ([]Order, error) {
	rows, err := s.db.Query(ctx, SelectSQL+` WHERE ($1 = '' OR o.status = $1) ORDER BY o.created_at DESC`, status)
	if err != nil {
		return nil, err
	}
	return CollectOrders(rows)
}

func (s store) history(ctx context.Context, orderID int64) ([]HistoryEntry, error) {
	rows, err := s.db.Query(ctx, `
		SELECT h.status, h.note, u.name, h.created_at
		FROM order_status_history h
		LEFT JOIN users u ON u.id = h.changed_by
		WHERE h.order_id = $1
		ORDER BY h.created_at, h.id`, orderID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (HistoryEntry, error) {
		var e HistoryEntry
		err := row.Scan(&e.Status, &e.Note, &e.ChangedByName, &e.CreatedAt)
		return e, err
	})
}

func (s store) cancel(ctx context.Context, orderID, userID int64) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var status string
		err := tx.QueryRow(ctx,
			`SELECT status FROM orders WHERE id = $1 AND user_id = $2 FOR UPDATE`, orderID, userID).Scan(&status)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if status != StatusPending && status != StatusAssigned {
			return ErrNotCancellable
		}
		if _, err := tx.Exec(ctx,
			`UPDATE orders SET status = 'cancelled', updated_at = now() WHERE id = $1`, orderID); err != nil {
			return err
		}
		return RecordStatus(ctx, tx, orderID, StatusCancelled, userID, "Cancelled by customer")
	})
}

func (s store) setStatus(ctx context.Context, orderID int64, status string, adminID int64) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		var courierID *int64
		err := tx.QueryRow(ctx, `SELECT courier_id FROM orders WHERE id = $1 FOR UPDATE`, orderID).Scan(&courierID)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		needsCourier := status != StatusPending && status != StatusCancelled
		if needsCourier && courierID == nil {
			return ErrNeedsCourier
		}
		if _, err := tx.Exec(ctx, `
			UPDATE orders
			SET status = $2,
			    courier_id = CASE WHEN $2 = 'pending' THEN NULL ELSE courier_id END,
			    updated_at = now()
			WHERE id = $1`, orderID, status); err != nil {
			return err
		}
		return RecordStatus(ctx, tx, orderID, status, adminID, "Status set by admin")
	})
}

func (s store) delete(ctx context.Context, orderID int64) error {
	tag, err := s.db.Exec(ctx, `DELETE FROM orders WHERE id = $1`, orderID)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}
