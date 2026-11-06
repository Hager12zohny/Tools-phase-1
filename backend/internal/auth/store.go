package auth

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	RoleUser    = "user"
	RoleCourier = "courier"
	RoleAdmin   = "admin"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrEmailTaken = errors.New("email already registered")
)

type User struct {
	ID           int64     `json:"id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	Phone        string    `json:"phone"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	PasswordHash string    `json:"-"`
}

type Courier struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	Phone        string `json:"phone"`
	ActiveOrders int    `json:"active_orders"`
}

type store struct {
	db *pgxpool.Pool
}

const userCols = `id, name, email, phone, role, created_at, password_hash`

func scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Name, &u.Email, &u.Phone, &u.Role, &u.CreatedAt, &u.PasswordHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, ErrNotFound
	}
	return u, err
}

func (s store) create(ctx context.Context, u User) (User, error) {
	row := s.db.QueryRow(ctx, `
		INSERT INTO users (name, email, phone, password_hash, role)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING `+userCols,
		u.Name, u.Email, u.Phone, u.PasswordHash, u.Role)
	created, err := scanUser(row)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return User{}, ErrEmailTaken
	}
	return created, err
}

func (s store) byEmail(ctx context.Context, email string) (User, error) {
	return scanUser(s.db.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE email = $1`, email))
}

func (s store) byID(ctx context.Context, id int64) (User, error) {
	return scanUser(s.db.QueryRow(ctx, `SELECT `+userCols+` FROM users WHERE id = $1`, id))
}

func (s store) couriers(ctx context.Context) ([]Courier, error) {
	rows, err := s.db.Query(ctx, `
		SELECT u.id, u.name, u.email, u.phone,
		       COUNT(o.id) FILTER (WHERE o.status IN ('assigned', 'accepted', 'picked_up', 'in_transit'))
		FROM users u
		LEFT JOIN orders o ON o.courier_id = u.id
		WHERE u.role = 'courier'
		GROUP BY u.id
		ORDER BY u.name`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (Courier, error) {
		var c Courier
		err := row.Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.ActiveOrders)
		return c, err
	})
}
