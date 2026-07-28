package cache

import (
	"context"
	"fmt"
	"sync"

	"github.com/redis/rueidis"

	"stock-view/backend/ent"
	"stock-view/backend/internal/config"
)

const StockPoolKey = "stock-view:pool"

var (
	Client rueidis.Client
	mu     sync.RWMutex
)

func Init(ctx context.Context, cfg config.RedisConfig) error {
	client, err := rueidis.NewClient(rueidis.ClientOption{
		InitAddress: []string{cfg.Address()},
		Username:    cfg.Username,
		Password:    cfg.Password,
	})
	if err != nil {
		return fmt.Errorf("create redis client: %w", err)
	}

	if err := client.Do(ctx, client.B().Ping().Build()).Error(); err != nil {
		client.Close()
		return fmt.Errorf("ping redis: %w", err)
	}

	mu.Lock()
	Client = client
	mu.Unlock()
	return nil
}

func LoadStockNames(ctx context.Context, entClient *ent.Client) error {
	mu.RLock()
	client := Client
	mu.RUnlock()
	if client == nil {
		return fmt.Errorf("redis client is not initialized")
	}

	names, err := entClient.Stock.Query().Select("name").Strings(ctx)
	if err != nil {
		return fmt.Errorf("query stock names: %w", err)
	}

	commands := []rueidis.Completed{client.B().Del().Key(StockPoolKey).Build()}
	if len(names) > 0 {
		commands = append(commands, client.B().Sadd().Key(StockPoolKey).Member(names...).Build())
	}

	for _, result := range client.DoMulti(ctx, commands...) {
		if err := result.Error(); err != nil {
			return fmt.Errorf("load stock names into redis: %w", err)
		}
	}
	return nil
}

func Close() {
	mu.Lock()
	defer mu.Unlock()
	if Client == nil {
		return
	}
	Client.Close()
	Client = nil
}
