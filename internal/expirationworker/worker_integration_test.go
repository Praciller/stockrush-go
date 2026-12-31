//go:build integration

package expirationworker

import (
	"context"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"stockrush-go/internal/database"
	metricspkg "stockrush-go/internal/metrics"
	"stockrush-go/internal/store"
)

func TestWorkerMetricsCountRestoredUnits(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		databaseURL = "postgres://stockrush:stockrush@localhost:5432/stockrush?sslmode=disable"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool, err := database.Open(ctx, databaseURL)
	if err != nil {
		t.Skipf("PostgreSQL unavailable: %v", err)
	}
	defer pool.Close()
	if err := database.Migrate(ctx, pool, "../../db/migrations"); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	dataStore := store.New(pool, time.Millisecond)
	status, err := dataStore.ResetDemo(ctx, 10)
	if err != nil {
		t.Fatalf("ResetDemo: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE flash_sales SET max_quantity_per_user=3 WHERE id=$1`, status.Sale.ID); err != nil {
		t.Fatalf("raise quantity limit: %v", err)
	}
	if _, err := dataStore.Reserve(ctx, status.Sale.ID, store.ReservationRequest{UserID: "buyer", Quantity: 3, IdempotencyKey: "buyer"}); err != nil {
		t.Fatalf("Reserve: %v", err)
	}

	registry := prometheus.NewRegistry()
	metrics := metricspkg.New(registry)
	workerCtx, stopWorker := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		Run(workerCtx, dataStore, 50, 5*time.Millisecond, metrics)
	}()
	scrape := func() string {
		res := httptest.NewRecorder()
		promhttp.HandlerFor(registry, promhttp.HandlerOpts{}).ServeHTTP(res, httptest.NewRequest("GET", "/metrics", nil))
		return res.Body.String()
	}
	for ctx.Err() == nil && !strings.Contains(scrape(), "\nstockrush_expired_reservations_total 1\n") {
		time.Sleep(5 * time.Millisecond)
	}
	stopWorker()
	<-done
	if body := scrape(); !strings.Contains(body, "\nstockrush_expired_reservations_total 1\n") || !strings.Contains(body, "\nstockrush_inventory_restorations_total 3\n") {
		t.Fatalf("metrics do not show one reservation and three restored units:\n%s", body)
	}
}
