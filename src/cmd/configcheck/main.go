package main

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"mavlink-device-management-service/internal/config"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	public := *cfg
	public.Secrets = config.Secrets{}
	raw, err := yaml.Marshal(&public)
	if err != nil {
		return err
	}
	fmt.Printf("env:      %s\n", cfg.Identity.Environment)
	fmt.Printf("yaml:     %s\n", cfg.YAMLPath)
	fmt.Printf("service:  %s\n", cfg.Identity.ServiceName)
	fmt.Printf("postgres.host: %s\n", cfg.Secrets.PostgresHost)
	fmt.Printf("postgres.database: %s\n", cfg.Postgres.Database)
	fmt.Printf("redis.host: %s\n", cfg.Secrets.RedisHost)
	if cfg.Kafka.Enabled {
		fmt.Printf("kafka.brokers: %s\n", cfg.Secrets.KafkaBrokers)
	}
	fmt.Printf("\n%s", raw)
	return nil
}
