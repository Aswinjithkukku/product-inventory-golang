package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/aswinjithkukku/product-inventory-api/ent"
	"github.com/aswinjithkukku/product-inventory-api/internal/config"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/lib/pq"
)

type Database struct {
	Client *ent.Client
	sqlDB  *sql.DB
}

func NewDatabase(cfg *config.Config) (*Database, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.DBName,
		cfg.Database.SSLMode,
	)

	sqlDB, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed opening database: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	drv := entsql.OpenDB(dialect.Postgres, sqlDB)

	client := ent.NewClient(ent.Driver(drv))

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := client.Schema.Create(ctx); err != nil {
		return nil, fmt.Errorf("failed creating schema resources: %w", err)
	}

	log.Println("Database schema migrated successfully")

	return &Database{
		Client: client,
		sqlDB:  sqlDB,
	}, nil
}

func (db *Database) Close() error {
	if err := db.Client.Close(); err != nil {
		return err
	}
	return db.sqlDB.Close()
}

func (db *Database) HealthCheck(ctx context.Context) error {
	return db.sqlDB.PingContext(ctx)
}

func (db *Database) GetStats() sql.DBStats {
	return db.sqlDB.Stats()
}
