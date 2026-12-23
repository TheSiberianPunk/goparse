package config

import (
	"errors"
	"os"
)

// здесь конфиги для бутстрапа
type Config struct {
	PostgresDSN  string
	KafkaBrokers string
	RedisAddr    string
	GRPCAddr     string
	HTTPAddr     string
}

func Load(service string) (Config, error) {
	var cfg Config
	cfg.PostgresDSN = os.Getenv("POSTGRES_DSN")
	cfg.KafkaBrokers = os.Getenv("KAFKA_BROKERS")
	cfg.RedisAddr = os.Getenv("REDIS_ADDR")

	switch service {
	case "parser":
		cfg.GRPCAddr = getenv("PARSER_GRPC_ADDR", ":9090")
		cfg.HTTPAddr = getenv("PARSER_HTTP_ADDR", ":8080")
	case "converter":
		cfg.GRPCAddr = getenv("CONVERTER_GRPC_ADDR", ":9091")
		cfg.HTTPAddr = getenv("CONVERTER_HTTP_ADDR", ":8081")
	}

	if cfg.PostgresDSN == "" {
		return cfg, errors.New("POSTGRES_DSN is required")
	}
	return cfg, nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
