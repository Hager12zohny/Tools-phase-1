package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"bostalite/internal/auth"
	"bostalite/internal/courier"
	"bostalite/internal/orders"
	"bostalite/internal/platform"
	"bostalite/migrations"
)

func main() {
	cfg := platform.LoadConfig()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := platform.OpenDB(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := migrations.Run(ctx, db); err != nil {
		log.Fatal(err)
	}

	authDeps := auth.Deps{DB: db, Secret: cfg.JWTSecret}
	if err := auth.SeedAdmin(ctx, authDeps, cfg.AdminEmail, cfg.AdminPassword); err != nil {
		log.Fatalf("seed admin: %v", err)
	}
	mw := auth.Middleware{Secret: cfg.JWTSecret}

	authRoutes := auth.Routes(authDeps)
	orderRoutes := orders.Routes(orders.Deps{DB: db, Middleware: mw})
	courierRoutes := courier.Routes(courier.Deps{DB: db, Middleware: mw})

	mux := http.NewServeMux()
	mux.Handle("/api/auth/", authRoutes)
	mux.Handle("/api/couriers", authRoutes)
	mux.Handle("/api/orders", orderRoutes)
	mux.Handle("/api/orders/", orderRoutes)
	mux.Handle("/api/admin/orders", orderRoutes)
	mux.Handle("/api/admin/orders/", orderRoutes)
	mux.Handle("/api/courier/", courierRoutes)
	mux.Handle("/api/admin/assignments", courierRoutes)
	mux.Handle("/api/admin/assignments/", courierRoutes)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		platform.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		platform.WriteError(w, http.StatusNotFound, "route not found")
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           platform.Logger(platform.CORS(cfg.CORSOrigin, mux)),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Printf("listening on :%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
