//go:build integration

package main

import (
	"slices"
	"testing"

	"stockrush-go/internal/commandtest"
	"stockrush-go/internal/database"
)

func TestLoadgenResetsOnlyTheConfirmedDatabase(t *testing.T) {
	env := commandtest.New(t)
	target, err := database.ResetTarget(env.URL)
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name string
		env  []string
		args []string
	}{
		{"no confirmation", nil, []string{"-attempts", "1"}},
		{"removed reset mode", nil, []string{"-mode", "reset"}},
		{"wrong target", nil, []string{"-attempts", "1", "-confirm-reset", "other:5432/other"}},
		{"reset disabled", []string{"DEMO_RESET_ENABLED=false"}, []string{"-attempts", "1", "-confirm-reset", target}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if out, err := env.Run(test.env, test.args...); err == nil {
				t.Errorf("loadgen succeeded, want refusal:\n%s", out)
			}
			if skus := env.SKUs(t); !slices.Equal(skus, []string{"REAL-1"}) {
				t.Fatalf("products = %v, want untouched REAL-1", skus)
			}
		})
	}
	if out, err := env.Run(nil, "-attempts", "200", "-confirm-reset", target); err != nil {
		t.Fatalf("confirmed loadgen: %v\n%s", err, out)
	}
	if skus := env.SKUs(t); !slices.Equal(skus, []string{"FLASH-100"}) {
		t.Fatalf("products = %v, want a fresh demo", skus)
	}
}
