package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5"

	"bostalite/internal/platform"
)

func main() {
	yes := flag.Bool("yes", false, "confirm deleting all orders, users and couriers")
	flag.Parse()
	if !*yes {
		fmt.Fprintln(os.Stderr, "This permanently deletes all orders, users and couriers (admins are kept).")
		fmt.Fprintln(os.Stderr, "Re-run with -yes to confirm.")
		os.Exit(2)
	}

	cfg := platform.LoadConfig()
	ctx := context.Background()
	db, err := platform.OpenDB(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var orders, users int64
	err = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM orders`).Scan(&orders); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `TRUNCATE order_status_history, orders RESTART IDENTITY`); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `DELETE FROM users WHERE role <> 'admin'`)
		users = tag.RowsAffected()
		return err
	})
	if err != nil {
		log.Fatalf("reset failed: %v", err)
	}
	fmt.Printf("Deleted %d orders and %d user/courier accounts. Admin accounts kept.\n", orders, users)
}
