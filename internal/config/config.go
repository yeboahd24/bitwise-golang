package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	Port      string
	DBUrl     string
	JWTSecret string
}

func Load() *Config {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	viper.SetDefault("PORT", "8080")
	viper.SetDefault("DATABASE_URL", "postgres://user:password@localhost:5432/bitwise?sslmode=disable")
	viper.SetDefault("JWT_SECRET", "your-secret-key")

	viper.AutomaticEnv()
	viper.ReadInConfig()

	return &Config{
		Port:      viper.GetString("PORT"),
		DBUrl:     viper.GetString("DATABASE_URL"),
		JWTSecret: viper.GetString("JWT_SECRET"),
	}
}