package db

import (
	"database/sql"
	"time"

	_ "github.com/lib/pq"
)

const defaultConnMaxLifetime = 30 * time.Minute

type Options struct {
	DriverName       string
	ConnectionString string
	ConnMaxLifetime  time.Duration
	MaxIdleConns     int
	MaxOpenConns     int
}

func Open(options Options) (*sql.DB, error) {
	conn, err := sql.Open(options.DriverName, options.ConnectionString)
	if err != nil {
		return nil, err
	}

	lifetime := options.ConnMaxLifetime
	if lifetime <= 0 {
		lifetime = defaultConnMaxLifetime
	}
	conn.SetConnMaxLifetime(lifetime)

	if options.MaxIdleConns > 0 {
		conn.SetMaxIdleConns(options.MaxIdleConns)
	}
	if options.MaxOpenConns > 0 {
		conn.SetMaxOpenConns(options.MaxOpenConns)
	}

	if err = conn.Ping(); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return conn, nil
}
