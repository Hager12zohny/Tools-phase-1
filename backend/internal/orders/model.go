package orders

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	StatusPending   = "pending"
	StatusAssigned  = "assigned"
	StatusAccepted  = "accepted"
	StatusPickedUp  = "picked_up"
	StatusInTransit = "in_transit"
	StatusDelivered = "delivered"
	StatusCancelled = "cancelled"
)

var Statuses = []string{
	StatusPending, StatusAssigned, StatusAccepted, StatusPickedUp, StatusInTransit, StatusDelivered, StatusCancelled,
}

func ValidStatus(s string) bool { return slices.Contains(Statuses, s) }

func IsFinal(s string) bool { return s == StatusDelivered || s == StatusCancelled }

var ErrNotFound = errors.New("order not found")

type Order struct {
	ID                 int64     `json:"id"`
	UserID             int64     `json:"user_id"`
	UserName           string    `json:"user_name"`
	CourierID          *int64    `json:"courier_id"`
	CourierName        *string   `json:"courier_name"`
	CourierPhone       *string   `json:"courier_phone"`
	PickupAddress      string    `json:"pickup_address"`
	DropoffAddress     string    `json:"dropoff_address"`
	RecipientName      string    `json:"recipient_name"`
	RecipientPhone     string    `json:"recipient_phone"`
	PackageDescription string    `json:"package_description"`
	PackageWeightKg    float64   `json:"package_weight_kg"`
	DeliveryFee        float64   `json:"delivery_fee"`
	DeliveryDate       string    `json:"delivery_date"`
	DeliveryTimeSlot   string    `json:"delivery_time_slot"`
	Status             string    `json:"status"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

const SelectSQL = `
	SELECT o.id, o.user_id, u.name, o.courier_id, c.name, c.phone,
	       o.pickup_address, o.dropoff_address, o.recipient_name, o.recipient_phone,
	       o.package_description, o.package_weight_kg::float8, o.delivery_fee::float8,
	       o.delivery_date, o.delivery_time_slot, o.status, o.created_at, o.updated_at
	FROM orders o
	JOIN users u ON u.id = o.user_id
	LEFT JOIN users c ON c.id = o.courier_id`

func ScanOrder(row pgx.Row) (Order, error) {
	var o Order
	var date time.Time
	err := row.Scan(&o.ID, &o.UserID, &o.UserName, &o.CourierID, &o.CourierName, &o.CourierPhone,
		&o.PickupAddress, &o.DropoffAddress, &o.RecipientName, &o.RecipientPhone,
		&o.PackageDescription, &o.PackageWeightKg, &o.DeliveryFee,
		&date, &o.DeliveryTimeSlot, &o.Status, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return o, ErrNotFound
	}
	o.DeliveryDate = date.Format(time.DateOnly)
	return o, err
}

func CollectOrders(rows pgx.Rows) ([]Order, error) {
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Order, error) { return ScanOrder(row) })
}

type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func RecordStatus(ctx context.Context, db Execer, orderID int64, status string, changedBy int64, note string) error {
	_, err := db.Exec(ctx,
		`INSERT INTO order_status_history (order_id, status, changed_by, note) VALUES ($1, $2, $3, $4)`,
		orderID, status, changedBy, note)
	return err
}
