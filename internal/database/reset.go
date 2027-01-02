package database

import (
	"errors"
	"fmt"
	"net"
	"strconv"

	"github.com/jackc/pgx/v5"
)

// ResetTarget identifies the database a URL connects to as host:port/database, without credentials.
func ResetTarget(databaseURL string) (string, error) {
	cfg, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		return "", fmt.Errorf("parse database configuration: %w", err)
	}
	for _, fallback := range cfg.Fallbacks {
		if fallback.Host != cfg.Host || fallback.Port != cfg.Port {
			return "", errors.New("cannot reset through a database URL with more than one host")
		}
	}
	return net.JoinHostPort(cfg.Host, strconv.Itoa(int(cfg.Port))) + "/" + cfg.Database, nil
}

// ConfirmReset refuses unless confirm names exactly the database that databaseURL connects to.
func ConfirmReset(databaseURL, confirm string) error {
	target, err := ResetTarget(databaseURL)
	if err != nil {
		return err
	}
	if confirm != target {
		return fmt.Errorf("this deletes every product, sale, reservation, order and payment in %s; pass -confirm-reset %s to continue", target, target)
	}
	return nil
}
