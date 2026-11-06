package auth

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Deps struct {
	DB     *pgxpool.Pool
	Secret string
}

func Routes(d Deps) http.Handler {
	h := handler{store: store{db: d.DB}, secret: d.Secret}
	mw := Middleware{Secret: d.Secret}
	admin := mw.RequireRole(RoleAdmin)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/auth/register", h.register)
	mux.HandleFunc("POST /api/auth/login", h.login)
	mux.Handle("GET /api/auth/me", mw.RequireAuth(http.HandlerFunc(h.me)))
	mux.Handle("GET /api/couriers", admin(http.HandlerFunc(h.listCouriers)))
	return mux
}
