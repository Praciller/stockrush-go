//go:build integration

package main

import (
	"slices"
	"testing"

	"stockrush-go/internal/commandtest"
	"stockrush-go/internal/database"
)

func TestResetDemoRequiresConfirmation(t *testing.T) {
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
		{"no confirmation", nil, nil},
		{"wrong target", nil, []string{"-confirm-reset", "other:5432/other"}},
		{"reset disabled", []string{"DEMO_RESET_ENABLED=false"}, []string{"-confirm-reset", target}},
	} {
		t.Run(test.name, func(t *testing.T) {
			if out, err := env.Run(test.env, test.args...); err == nil {
				t.Errorf("reset-demo succeeded, want refusal:\n%s", out)
			}
			if skus := env.SKUs(t); !slices.Equal(skus, []string{"REAL-1"}) {
				t.Fatalf("products = %v, want untouched REAL-1", skus)
			}
		})
	}
	if out, err := env.Run(nil, "-confirm-reset", target); err != nil {
		t.Fatalf("confirmed reset-demo: %v\n%s", err, out)
	}
	if skus := env.SKUs(t); !slices.Equal(skus, []string{"FLASH-100"}) {
		t.Fatalf("products = %v, want a fresh demo", skus)
	}
}
