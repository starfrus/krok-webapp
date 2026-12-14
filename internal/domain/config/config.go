package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	Server   Server   `mapstructure:"server"`
	DataBase DataBase `mapstructure:"db"`
	Logger   Logger   `mapstructure:"logger"`
}

type Server struct {
	Host string `mapstructure:"host" required:"true"`
	Port int    `mapstructure:"port" required:"true"`
}

type DataBase struct {
	Host     string        `mapstructure:"host" required:"true"`
	Port     int           `mapstructure:"port" required:"true"`
	DBName   string        `mapstructure:"name" required:"true"`
	UserName string        `mapstructure:"username" required:"true"`
	Password string        `mapstructure:"password" required:"true"`
	SSLMode  string        `mapstructure:"sslmode" default:"disable"`
	Timeout  time.Duration `mapstructure:"timeout" required:"true"`
}

type Logger struct {
	Level  string `mapstructure:"level"`
	Folder string `mapstructure:"folder"`
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	viper.SetDefault("server.host", "localhost")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("db.host", "localhost")
	viper.SetDefault("db.port", 5432)
	viper.SetDefault("db.name", "krok-postgres-server") // нужно ли ставить default?
	viper.SetDefault("db.username", "krokusername")     // нужно ли ставить default?
	viper.SetDefault("db.password", "krokpassword")     // нужно ли ставить default?
	viper.SetDefault("db.sslmode", "disable")
	viper.SetDefault("db.timeout", 3*time.Second)
	viper.SetDefault("logger.level", "DEBUG")
	viper.SetDefault("logger.folder", "/logs")

	viper.SetEnvPrefix("MYAPP")

	viper.AutomaticEnv()

	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config:%w", err)
	}

	return &cfg, nil
}

func LoadConfigMust() *Config {
	cfg, err := LoadConfig()
	if err != nil {
		panic(fmt.Errorf("get config:%w", err))
	}
	return cfg
}
