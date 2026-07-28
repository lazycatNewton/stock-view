package config

import (
	"context"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/nacos-group/nacos-sdk-go/v2/clients"
	"github.com/nacos-group/nacos-sdk-go/v2/common/constant"
	"github.com/nacos-group/nacos-sdk-go/v2/vo"
	"gopkg.in/yaml.v3"
)

type Config struct {
	AppEnv      string         `yaml:"app_env"`
	Port        string         `yaml:"port"`
	Database    DatabaseConfig `yaml:"database"`
	Redis       RedisConfig    `yaml:"redis"`
	CORSOrigins []string       `yaml:"cors_origins"`
	AutoMigrate bool           `yaml:"auto_migrate"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	Name     string `yaml:"name"`
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

func (r RedisConfig) Address() string {
	return net.JoinHostPort(r.Host, r.Port)
}

type NacosConfig struct {
	Enabled    bool
	ServerAddr string
	ServerPort uint64
	Namespace  string
	Username   string
	Password   string
	DataID     string
	Group      string
	Timeout    time.Duration
}

func (d DatabaseConfig) DSN() string {
	return (&mysql.Config{
		User:      d.User,
		Passwd:    d.Password,
		Net:       "tcp",
		Addr:      net.JoinHostPort(d.Host, d.Port),
		DBName:    d.Name,
		ParseTime: true,
		Loc:       time.Local,
		Params: map[string]string{
			"charset": "utf8mb4",
		},
	}).FormatDSN()
}

// Load reads local application settings and, when enabled, obtains the MySQL
// and Redis connection settings from Nacos. Nacos connection settings always
// come from the environment so the client can locate its bootstrap config.
func Load(ctx context.Context) (Config, error) {
	if err := ctx.Err(); err != nil {
		return Config{}, err
	}

	cfg := loadEnv()
	nacos := loadNacosEnv()
	if !nacos.Enabled {
		return cfg, nil
	}

	content, err := getNacosConfig(nacos)
	if err != nil {
		return Config{}, fmt.Errorf("get Nacos config %q in group %q: %w", nacos.DataID, nacos.Group, err)
	}
	if strings.TrimSpace(content) == "" {
		return Config{}, fmt.Errorf("Nacos config %q in group %q is empty", nacos.DataID, nacos.Group)
	}
	cfg, err = applyNacosConfig(cfg, content)
	if err != nil {
		return Config{}, fmt.Errorf("decode Nacos config %q: %w", nacos.DataID, err)
	}

	return cfg, nil
}

func applyNacosConfig(base Config, content string) (Config, error) {
	var remote struct {
		Database DatabaseConfig `yaml:"database"`
		Redis    RedisConfig    `yaml:"redis"`
	}
	if err := yaml.Unmarshal([]byte(content), &remote); err != nil {
		return Config{}, err
	}
	if err := validateRemoteStorageConfig(remote.Database, remote.Redis); err != nil {
		return Config{}, err
	}

	base.Database = remote.Database
	base.Redis = remote.Redis
	return base, nil
}

func validateRemoteStorageConfig(database DatabaseConfig, redis RedisConfig) error {
	if database.Host == "" || database.Port == "" || database.User == "" || database.Name == "" {
		return fmt.Errorf("Nacos database config requires host, port, user, and name")
	}
	if redis.Host == "" || redis.Port == "" || redis.Username == "" || redis.Password == "" {
		return fmt.Errorf("Nacos Redis config requires host, port, username, and password")
	}
	return nil
}

func loadEnv() Config {
	return Config{
		AppEnv: getEnv("APP_ENV", "development"),
		Port:   getEnv("PORT", "8080"),
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "3306"),
			User:     getEnv("DB_USER", "stock_view"),
			Password: getEnv("DB_PASSWORD", "stock_view"),
			Name:     getEnv("DB_NAME", "stock_view"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Username: getEnv("REDIS_USERNAME", "default"),
			Password: getEnv("REDIS_PASSWORD", "stock_view"),
		},
		CORSOrigins: splitCSV(getEnv("CORS_ORIGINS", "http://localhost:5173")),
		AutoMigrate: getEnv("AUTO_MIGRATE", "true") != "false",
	}
}

func loadNacosEnv() NacosConfig {
	return NacosConfig{
		Enabled:    getEnv("NACOS_ENABLED", "false") == "true",
		ServerAddr: getEnv("NACOS_SERVER_ADDR", "localhost"),
		ServerPort: uintEnv("NACOS_SERVER_PORT", 8848),
		Namespace:  getEnv("NACOS_NAMESPACE_ID", ""),
		Username:   strings.TrimSpace(os.Getenv("NACOS_USERNAME")),
		Password:   os.Getenv("NACOS_PASSWORD"),
		DataID:     getEnv("NACOS_DATA_ID", "stock-view.yaml"),
		Group:      getEnv("NACOS_GROUP", "DEFAULT_GROUP"),
		Timeout:    time.Duration(uintEnv("NACOS_TIMEOUT_MS", 5000)) * time.Millisecond,
	}
}

func getNacosConfig(cfg NacosConfig) (string, error) {
	client, err := clients.NewConfigClient(vo.NacosClientParam{
		ClientConfig: &constant.ClientConfig{
			NamespaceId:         cfg.Namespace,
			TimeoutMs:           uint64(cfg.Timeout.Milliseconds()),
			NotLoadCacheAtStart: true,
			Username:            cfg.Username,
			Password:            cfg.Password,
		},
		ServerConfigs: []constant.ServerConfig{{
			IpAddr: cfg.ServerAddr,
			Port:   cfg.ServerPort,
		}},
	})
	if err != nil {
		return "", err
	}

	return client.GetConfig(vo.ConfigParam{
		DataId: cfg.DataID,
		Group:  cfg.Group,
	})
}

func getEnv(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func uintEnv(key string, fallback uint64) uint64 {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseUint(value, 10, 64)
	if err != nil || parsed == 0 {
		return fallback
	}
	return parsed
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
