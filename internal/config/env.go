package config

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	AppEnv      string `mapstructure:"APP_ENV"`
	Port        string `mapstructure:"PORT"`
	DatabaseUrl string `mapstructure:"DATABASE_URL"`
	Redis       struct {
		Url         string `mapstructure:"REDIS_URL"`
		Password    string `mapstructure:"REDIS_PASSWORD"`
		Db          int    `mapstructure:"REDIS_DB"`
		DbQueue     int    `mapstructure:"REDIS_DB_QUEUE"`
		DbRateLimit int    `mapstructure:"REDIS_DB_RATE_LIMIT"`
	}
}

func NewConfig() *Config {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		fmt.Println("Error reading config file:", err)
	}

	var cfg Config

	if err := viper.Unmarshal(&cfg); err != nil {
		slog.Error("Unable to decode into struct", "err", err)
		os.Exit(1)
	}
	return &cfg
}

var ENVS = NewConfig()
