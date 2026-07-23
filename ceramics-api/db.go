package main

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	_ "github.com/lib/pq"
)

// DB wraps sql.DB with a convenience alias.
type DB struct {
	*sql.DB
}

// initDB opens a Postgres connection (using CERAMICS_DB_URL or individual
// CERAMICS_DB_* env vars) and runs schema migrations.
func initDB() (*DB, error) {
	dsn := buildDSN()

	var db *sql.DB
	var err error

	// Retry connection — Postgres may still be starting when the pod comes up.
	for attempt := 1; attempt <= 15; attempt++ {
		db, err = sql.Open("postgres", dsn)
		if err != nil {
			return nil, fmt.Errorf("sql.Open: %w", err)
		}
		if err = db.Ping(); err == nil {
			break
		}
		log.Printf("db not ready (attempt %d/15): %v", attempt, err)
		db.Close()
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		return nil, fmt.Errorf("db.Ping after retries: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	d := &DB{db}
	if err := d.migrate(); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return d, nil
}

// buildDSN prefers the fully-formed CERAMICS_DB_URL injected by OpenChoreo;
// falls back to constructing a DSN from individual fields or local defaults.
func buildDSN() string {
	if url := getEnv("CERAMICS_DB_URL", ""); url != "" {
		return url
	}
	host := getEnv("CERAMICS_DB_HOST", "localhost")
	port := getEnv("CERAMICS_DB_PORT", "5432")
	user := getEnv("CERAMICS_DB_USERNAME", "postgres")
	pass := getEnv("CERAMICS_DB_PASSWORD", "postgres")
	dbname := getEnv("CERAMICS_DB_DATABASE", "ceramics")
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		host, port, user, pass, dbname,
	)
}

// migrate creates all required tables if they do not already exist.
func (db *DB) migrate() error {
	_, err := db.Exec(`
		CREATE EXTENSION IF NOT EXISTS "pgcrypto";

		CREATE TABLE IF NOT EXISTS products (
			id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
			name           TEXT        NOT NULL,
			description    TEXT,
			price          NUMERIC(10,2) NOT NULL,
			category       TEXT        NOT NULL,
			materials      TEXT,
			dimensions     TEXT,
			images         JSONB       NOT NULL DEFAULT '[]',
			stock_quantity INTEGER     NOT NULL DEFAULT 0,
			created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);

		CREATE TABLE IF NOT EXISTS carts (
			id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
			owner_id   TEXT        NOT NULL,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			CONSTRAINT carts_owner_id_unique UNIQUE (owner_id)
		);

		CREATE TABLE IF NOT EXISTS cart_items (
			id                   UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
			cart_id              UUID          NOT NULL REFERENCES carts(id) ON DELETE CASCADE,
			product_id           UUID          NOT NULL REFERENCES products(id),
			quantity             INTEGER       NOT NULL CHECK (quantity > 0),
			unit_price_snapshot  NUMERIC(10,2) NOT NULL,
			CONSTRAINT cart_items_unique UNIQUE (cart_id, product_id)
		);

		CREATE TABLE IF NOT EXISTS orders (
			id                UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
			customer_id       TEXT,
			items             JSONB         NOT NULL DEFAULT '[]',
			shipping_address  JSONB         NOT NULL,
			contact_email     TEXT          NOT NULL,
			contact_phone     TEXT,
			subtotal          NUMERIC(10,2) NOT NULL,
			tax               NUMERIC(10,2) NOT NULL,
			shipping          NUMERIC(10,2) NOT NULL,
			total             NUMERIC(10,2) NOT NULL,
			status            TEXT          NOT NULL DEFAULT 'placed',
			payment_reference TEXT,
			created_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
			updated_at        TIMESTAMPTZ   NOT NULL DEFAULT NOW()
		);

		CREATE TABLE IF NOT EXISTS order_status_events (
			id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
			order_id   UUID        NOT NULL REFERENCES orders(id),
			status     TEXT        NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);

		CREATE TABLE IF NOT EXISTS addresses (
			id          UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
			customer_id TEXT    NOT NULL,
			line1       TEXT    NOT NULL,
			line2       TEXT,
			city        TEXT    NOT NULL,
			region      TEXT    NOT NULL,
			postal_code TEXT    NOT NULL,
			country     TEXT    NOT NULL,
			is_default  BOOLEAN NOT NULL DEFAULT FALSE
		);
	`)
	return err
}
