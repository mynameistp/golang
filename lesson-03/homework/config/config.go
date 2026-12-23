package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	JWT      JWTConfig      `mapstructure:"jwt"`
}

type ServerConfig struct {
	Port string `mapstructure:"port"`
	Host string `mapstructure:"host"`
	Mode string `mapstructure:"mode"` // debug / release / test
}

type DatabaseConfig struct {
	DBType   string `mapstructure:"dbtype"` // sqlite / mysql / postgres
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
}

type JWTConfig struct {
	Secret string        `mapstructure:"secret"`
	Expire time.Duration `mapstructure:"expire"`
}

func (s ServerConfig) Addr() string { return s.Host + ":" + s.Port }

// Load 读取指定路径的配置文件；.env 中的 JWT_SECRET 会覆盖 yaml 中的 jwt.secret。
func Load(path string) (*Config, error) {
	_ = godotenv.Load() // .env 不存在时忽略

	v := viper.New()
	v.SetConfigFile(path)
	v.SetDefault("server.port", "8080")
	v.SetDefault("server.host", "0.0.0.0")
	v.SetDefault("server.mode", "debug")
	v.SetDefault("database.dbtype", "sqlite")
	v.SetDefault("database.dbname", "blog")
	v.SetDefault("jwt.expire", "24h")

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	if s := os.Getenv("JWT_SECRET"); s != "" {
		cfg.JWT.Secret = s
	}
	if cfg.JWT.Secret == "" {
		return nil, fmt.Errorf("jwt secret is empty")
	}
	return &cfg, nil
}
