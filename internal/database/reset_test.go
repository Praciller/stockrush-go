package database

import (
	"strings"
	"testing"
)

func TestConfirmResetRequiresExactTarget(t *testing.T) {
	const url = "postgres://app:s3cret@db.example.com:6543/shop?sslmode=require"
	if err := ConfirmReset(url, "db.example.com:6543/shop"); err != nil {
		t.Fatalf("ConfirmReset() with matching target error = %v", err)
	}
	for _, confirm := range []string{"", "yes", "shop", "localhost:5432/stockrush", "db.example.com/shop", "DB.example.com:6543/shop"} {
		err := ConfirmReset(url, confirm)
		if err == nil || !strings.Contains(err.Error(), "db.example.com:6543/shop") {
			t.Errorf("ConfirmReset(%q) error = %v, want refusal naming the target", confirm, err)
		} else if strings.Contains(err.Error(), "s3cret") {
			t.Errorf("ConfirmReset(%q) error leaks the password: %v", confirm, err)
		}
	}
}

func TestConfirmResetUsesTheEffectiveTarget(t *testing.T) {
	if err := ConfirmReset("postgres://app@localhost/stockrush?host=db.example.com&sslmode=disable", "localhost:5432/stockrush"); err == nil {
		t.Error("ConfirmReset() accepted the URL host although a parameter overrides it")
	}
	if err := ConfirmReset("postgres://app@localhost:5432,db.example.com:5432/stockrush?sslmode=disable", "localhost:5432/stockrush"); err == nil {
		t.Error("ConfirmReset() accepted a URL that can fall back to another host")
	}
}
