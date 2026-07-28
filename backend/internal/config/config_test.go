package config

import "testing"

func TestApplyNacosConfigOverlaysEnvironmentDefaults(t *testing.T) {
	base := Config{
		AppEnv: "development",
		Port:   "8080",
		Database: DatabaseConfig{
			Host:     "localhost",
			Port:     "3306",
			User:     "stock_view",
			Password: "local-password",
			Name:     "stock_view",
		},
		Redis: RedisConfig{
			Host:     "localhost",
			Port:     "6379",
			Username: "default",
			Password: "local-password",
		},
		CORSOrigins: []string{"http://localhost:5173"},
		AutoMigrate: true,
	}

	cfg, err := applyNacosConfig(base, `
database:
  host: mysql
  port: "3306"
  user: stock_view
  password: nacos-password
  name: stock_view
redis:
  host: redis
  port: "6379"
  username: stock-view
  password: redis-password
`)
	if err != nil {
		t.Fatalf("apply Nacos config: %v", err)
	}

	if cfg.AppEnv != "development" || cfg.Port != "8080" {
		t.Fatalf("unexpected app config: %+v", cfg)
	}
	if cfg.Database.Host != "mysql" || cfg.Database.Port != "3306" || cfg.Database.User != "stock_view" || cfg.Database.Password != "nacos-password" {
		t.Fatalf("unexpected database config: %+v", cfg.Database)
	}
	if cfg.Redis.Host != "redis" || cfg.Redis.Port != "6379" || cfg.Redis.Username != "stock-view" || cfg.Redis.Password != "redis-password" {
		t.Fatalf("unexpected Redis config: %+v", cfg.Redis)
	}
	if len(cfg.CORSOrigins) != 1 || cfg.CORSOrigins[0] != "http://localhost:5173" || !cfg.AutoMigrate {
		t.Fatalf("unexpected runtime config: %+v", cfg)
	}
}

func TestRedisAddress(t *testing.T) {
	cfg := RedisConfig{Host: "2001:db8::1", Port: "6379"}
	if got := cfg.Address(); got != "[2001:db8::1]:6379" {
		t.Fatalf("unexpected Redis address: %q", got)
	}
}

func TestApplyNacosConfigRejectsInvalidYAML(t *testing.T) {
	if _, err := applyNacosConfig(Config{}, "database: ["); err == nil {
		t.Fatal("expected YAML decoding to fail")
	}
}

func TestApplyNacosConfigRequiresMySQLAndRedis(t *testing.T) {
	if _, err := applyNacosConfig(Config{}, "database:\n  host: mysql\n"); err == nil {
		t.Fatal("expected incomplete remote storage config to fail")
	}
}

func TestLoadNacosEnv(t *testing.T) {
	t.Setenv("NACOS_ENABLED", "true")
	t.Setenv("NACOS_SERVER_PORT", "9848")
	t.Setenv("NACOS_TIMEOUT_MS", "3000")

	cfg := loadNacosEnv()
	if !cfg.Enabled || cfg.ServerPort != 9848 || cfg.Timeout.Milliseconds() != 3000 {
		t.Fatalf("unexpected Nacos config: %+v", cfg)
	}
}
