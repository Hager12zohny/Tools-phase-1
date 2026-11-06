package courier

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"bostalite/internal/auth"
)

type Deps struct {
	DB         *pgxpool.Pool
	Middleware auth.Middleware
}

func Routes(d Deps) http.Handler {
	h := handler{store: store{db: d.DB}}
	courier := d.Middleware.RequireRole(auth.RoleCourier)
	admin := d.Middleware.RequireRole(auth.RoleAdmin)

	mux := http.NewServeMux()
	mux.Handle("GET /api/courier/orders", courier(http.HandlerFunc(h.mine)))
	mux.Handle("POST /api/courier/orders/{id}/accept", courier(http.HandlerFunc(h.accept)))
	mux.Handle("POST /api/courier/orders/{id}/decline", courier(http.HandlerFunc(h.decline)))
	mux.Handle("PATCH /api/courier/orders/{id}/status", courier(http.HandlerFunc(h.updateStatus)))

	mux.Handle("GET /api/admin/assignments", admin(http.HandlerFunc(h.assignments)))
	mux.Handle("PUT /api/admin/assignments/{id}", admin(http.HandlerFunc(h.reassign)))
	return mux
}
