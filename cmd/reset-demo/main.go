// Command reset-demo deletes every business row and seeds a fresh synthetic demo.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"stockrush-go/internal/config"
	"stockrush-go/internal/database"
	"stockrush-go/internal/store"
)

func main() {
	confirm := flag.String("confirm-reset", "", "host:port/database whose rows will all be deleted")
	flag.Parse()
	cfg, err := config.Load()
	if err != nil {
		fail(err)
	}
	if !cfg.DemoResetEnabled {
		fail(errors.New("DEMO_RESET_ENABLED must be true to reset the demo"))
	}
	if err := database.ConfirmReset(cfg.DatabaseURL, *confirm); err != nil {
		fail(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, err := database.OpenWithOptions(ctx, cfg.DatabaseURL, database.Options{
		MaxConns: cfg.DatabaseMaxConns, MinConns: cfg.DatabaseMinConns, MaxConnLifetime: cfg.DatabaseMaxConnLifetime,
		StatementTimeout: cfg.DatabaseStatementTimeout, TransactionTimeout: cfg.DatabaseTransactionTimeout,
	})
	if err != nil {
		fail(err)
	}
	defer pool.Close()
	status, err := store.New(pool, cfg.ReservationTTL).ResetDemo(ctx, 100)
	if err != nil {
		fail(err)
	}
	fmt.Printf("demo reset: sale=%s inventory=%d\n", status.Sale.ID, status.Product.Available)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
