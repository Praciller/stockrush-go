//go:build integration

package store

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"stockrush-go/internal/domain"
)

func emptyDatabase(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()
	ctx, pool := testDatabase(t)
	if _, err := pool.Exec(ctx, `TRUNCATE public_demo_actions,domain_events,payments,idempotency_keys,orders,reservations,flash_sales,inventory,products`); err != nil {
		t.Fatalf("empty database: %v", err)
	}
	return ctx, pool
}

func TestEnsurePublicDemoRefusesNonEmptyDatabaseWithoutDemo(t *testing.T) {
	ctx, pool := emptyDatabase(t)
	s := New(pool, 2*time.Minute)
	product, err := s.CreateProduct(ctx, CreateProductInput{SKU: "REAL-1", Name: "Existing product", Currency: "THB", Inventory: 7, Active: true})
	if err != nil {
		t.Fatalf("CreateProduct: %v", err)
	}
	now := time.Now().UTC()
	sale, err := s.CreateSale(ctx, CreateSaleInput{ProductID: product.ID, StartsAt: now.Add(-time.Minute), EndsAt: now.Add(time.Hour), AllocatedStock: 7, MaxQuantityPerUser: 1})
	if err != nil {
		t.Fatalf("CreateSale: %v", err)
	}
	if _, err := s.SetSaleState(ctx, sale.ID, domain.SaleActive); err != nil {
		t.Fatalf("SetSaleState: %v", err)
	}
	if _, err := s.Reserve(ctx, sale.ID, ReservationRequest{UserID: "real-buyer", Quantity: 1, IdempotencyKey: "real-key"}); err != nil {
		t.Fatalf("Reserve: %v", err)
	}
	before := rowCounts(t, ctx, pool)

	if _, err := s.EnsurePublicDemo(ctx, 100); !errors.Is(err, ErrDatabaseNotEmpty) {
		t.Errorf("EnsurePublicDemo error = %v, want ErrDatabaseNotEmpty", err)
	}
	if after := rowCounts(t, ctx, pool); after != before {
		t.Errorf("seeding changed existing rows\nbefore: %s\nafter:  %s", before, after)
	}
}

// Every table that a reset would empty must block seeding on its own.
func TestEnsurePublicDemoRefusesAnyLeftoverRow(t *testing.T) {
	for name, insert := range map[string]string{
		"public_demo_actions": `INSERT INTO public_demo_actions(idempotency_key) VALUES ('leftover')`,
		"idempotency_keys":    `INSERT INTO idempotency_keys(key,scope,user_id,request_fingerprint,expires_at) VALUES ('leftover','s','u','f',now())`,
		"domain_events":       `INSERT INTO domain_events(id,aggregate_type,aggregate_id,event_type) VALUES (gen_random_uuid(),'order',gen_random_uuid(),'order.created')`,
	} {
		t.Run(name, func(t *testing.T) {
			ctx, pool := emptyDatabase(t)
			if _, err := pool.Exec(ctx, insert); err != nil {
				t.Fatal(err)
			}
			before := rowCounts(t, ctx, pool)
			if _, err := New(pool, time.Minute).EnsurePublicDemo(ctx, 100); !errors.Is(err, ErrDatabaseNotEmpty) {
				t.Errorf("EnsurePublicDemo error = %v, want ErrDatabaseNotEmpty", err)
			}
			if after := rowCounts(t, ctx, pool); after != before {
				t.Errorf("rows before %s, after %s", before, after)
			}
		})
	}
}

func TestEnsurePublicDemoSeedsEmptyDatabaseOnceAndKeepsActivity(t *testing.T) {
	ctx, pool := emptyDatabase(t)
	s := New(pool, 2*time.Minute)

	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			if _, err := s.EnsurePublicDemo(ctx, 100); err != nil {
				t.Errorf("concurrent EnsurePublicDemo: %v", err)
			}
		}()
	}
	close(start)
	wg.Wait()

	first, err := s.ReservePublicDemo(ctx, "visitor", 10)
	if err != nil {
		t.Fatalf("ReservePublicDemo: %v", err)
	}
	status, err := s.EnsurePublicDemo(ctx, 100)
	if err != nil {
		t.Fatalf("restart EnsurePublicDemo: %v", err)
	}
	if status.Product.SKU != "FLASH-100" || status.Product.Available != 99 || status.Reservations != 1 {
		t.Fatalf("status after restart = %+v, want the seeded demo with one reservation", status)
	}
	if _, err := s.GetReservation(ctx, first.Reservation.ID); err != nil {
		t.Fatalf("reservation lost after restart: %v", err)
	}
}

func rowCounts(t *testing.T, ctx context.Context, pool *pgxpool.Pool) string {
	t.Helper()
	var counts string
	if err := pool.QueryRow(ctx, `SELECT format('products=%s inventory=%s sales=%s reservations=%s orders=%s payments=%s events=%s keys=%s actions=%s',
		(SELECT count(*) FROM products),(SELECT count(*) FROM inventory),(SELECT count(*) FROM flash_sales),
		(SELECT count(*) FROM reservations),(SELECT count(*) FROM orders),(SELECT count(*) FROM payments),
		(SELECT count(*) FROM domain_events),(SELECT count(*) FROM idempotency_keys),(SELECT count(*) FROM public_demo_actions))`).Scan(&counts); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	return counts
}
