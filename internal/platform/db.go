package platform

import (
	"context"
	"database/sql"
	"time"
)

// OpenDB opens a PostgreSQL connection pool using pgx stdlib driver.
func OpenDB(cfg Config) (*sql.DB, error) {
	if cfg.DBDSN == "" {
		return nil, nil
	}

	db, err := sql.Open("pgx", cfg.DBDSN)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(cfg.DBMaxOpen)
	db.SetMaxIdleConns(cfg.DBMaxIdle)
	db.SetConnMaxLifetime(cfg.DBMaxLife)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, err
	}
	return db, nil
}
