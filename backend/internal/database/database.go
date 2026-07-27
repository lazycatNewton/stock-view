package database

import (
	"context"
	"fmt"
	"sync"

	"entgo.io/ent/dialect"
	_ "github.com/go-sql-driver/mysql"

	"stock-view/backend/ent"
	"stock-view/backend/ent/migrate"
	"stock-view/backend/internal/config"
)

var (
	Ent *ent.Client
	mu  sync.RWMutex
)

func Open(ctx context.Context, cfg config.DatabaseConfig, autoMigrate bool) (*ent.Client, error) {
	client, err := ent.Open(dialect.MySQL, cfg.DSN(), ent.Debug())
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if autoMigrate {
		if err := client.Schema.Create(ctx, migrate.WithDropColumn(true), migrate.WithDropIndex(true)); err != nil {
			_ = client.Close()
			return nil, fmt.Errorf("migrate schema: %w", err)
		}
	}

	return client, nil
}

func Init(ctx context.Context, cfg config.DatabaseConfig, autoMigrate bool) error {
	client, err := Open(ctx, cfg, autoMigrate)
	if err != nil {
		return err
	}

	mu.Lock()
	Ent = client
	mu.Unlock()
	return nil
}

func Close() error {
	mu.Lock()
	defer mu.Unlock()
	if Ent == nil {
		return nil
	}
	err := Ent.Close()
	Ent = nil
	return err
}
