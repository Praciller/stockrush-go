//go:build integration

// Package commandtest runs the repository's commands against the disposable test database.
package commandtest

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"stockrush-go/internal/database"
	"stockrush-go/internal/store"
)

type Env struct {
	Ctx   context.Context
	URL   string
	Store *store.Store
	bin   string
	dir   string
}

// New builds the command in the current package directory and leaves the database with one non-demo product.
func New(t *testing.T) *Env {
	t.Helper()
	env := &Env{URL: os.Getenv("TEST_DATABASE_URL"), dir: t.TempDir()}
	if env.URL == "" {
		env.URL = "postgres://stockrush:stockrush@localhost:5432/stockrush?sslmode=disable"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	t.Cleanup(cancel)
	env.Ctx = ctx
	pool, err := database.Open(ctx, env.URL)
	if err != nil {
		t.Skipf("PostgreSQL unavailable: %v", err)
	}
	t.Cleanup(pool.Close)
	if err := database.Migrate(ctx, pool, "../../db/migrations"); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	// Commands read migrations from, and write reports to, their working directory.
	if err := os.CopyFS(filepath.Join(env.dir, "db"), os.DirFS("../../db")); err != nil {
		t.Fatal(err)
	}
	env.bin = filepath.Join(env.dir, "command.exe")
	if out, err := exec.CommandContext(ctx, "go", "build", "-o", env.bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build command: %v\n%s", err, out)
	}
	env.Store = store.New(pool, 2*time.Minute)
	if _, err := pool.Exec(ctx, `TRUNCATE public_demo_actions,domain_events,payments,idempotency_keys,orders,reservations,flash_sales,inventory,products`); err != nil {
		t.Fatalf("empty database: %v", err)
	}
	if _, err := env.Store.CreateProduct(ctx, store.CreateProductInput{SKU: "REAL-1", Name: "Existing product", Currency: "THB", Inventory: 7, Active: true}); err != nil {
		t.Fatalf("CreateProduct: %v", err)
	}
	return env
}

// Run executes the command in development with extra environment entries.
func (e *Env) Run(extraEnv []string, args ...string) (string, error) {
	cmd := exec.CommandContext(e.Ctx, e.bin, args...)
	cmd.Dir = e.dir
	cmd.Env = append(append(os.Environ(), "APP_ENV=development", "DEMO_RESET_ENABLED=", "DATABASE_URL="+e.URL), extraEnv...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// SKUs lists the products left in the database.
func (e *Env) SKUs(t *testing.T) []string {
	t.Helper()
	products, err := e.Store.ListProducts(e.Ctx)
	if err != nil {
		t.Fatalf("ListProducts: %v", err)
	}
	skus := make([]string, 0, len(products))
	for _, product := range products {
		skus = append(skus, product.SKU)
	}
	return skus
}
