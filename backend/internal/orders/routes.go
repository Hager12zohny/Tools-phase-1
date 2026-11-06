package orders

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
	user := d.Middleware.RequireRole(auth.RoleUser)
	admin := d.Middleware.RequireRole(auth.RoleAdmin)
	anyone := d.Middleware.RequireAuth

	mux := http.NewServeMux()
	mux.Handle("POST /api/orders", user(http.HandlerFunc(h.create)))
	mux.Handle("GET /api/orders/mine", user(http.HandlerFunc(h.mine)))
	mux.Handle("GET /api/orders/{id}", anyone(http.HandlerFunc(h.details)))
	mux.Handle("POST /api/orders/{id}/cancel", user(http.HandlerFunc(h.cancel)))

	mux.Handle("GET /api/admin/orders", admin(http.HandlerFunc(h.adminList)))
	mux.Handle("PATCH /api/admin/orders/{id}/status", admin(http.HandlerFunc(h.adminSetStatus)))
	mux.Handle("DELETE /api/admin/orders/{id}", admin(http.HandlerFunc(h.adminDelete)))
	return mux
}
