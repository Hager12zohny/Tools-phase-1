package orders

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func leastBusyCourier(ctx context.Context, tx pgx.Tx) (id int64, name string, ok bool, err error) {
	err = tx.QueryRow(ctx, `
		SELECT u.id, u.name
		FROM users u
		LEFT JOIN orders o ON o.courier_id = u.id
		     AND o.status IN ('assigned', 'accepted', 'picked_up', 'in_transit')
		WHERE u.role = 'courier'
		GROUP BY u.id
		ORDER BY COUNT(o.id), u.id
		LIMIT 1`).Scan(&id, &name)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, "", false, nil
	}
	return id, name, err == nil, err
}
