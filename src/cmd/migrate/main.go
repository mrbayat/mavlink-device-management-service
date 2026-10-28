package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"mavlink-device-management-service/internal/config"
)

func main() {
	var (
		migrationsPath = flag.String("path", "file://migrations", "migrations source URL (e.g. file://migrations)")
		command        = flag.String("cmd", "up", "command: up | down | goto | version | force")
		arg            = flag.String("arg", "", "command argument (e.g. version number / steps)")
	)
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("migrate: cmd=%s yaml=%s target=%s:%s/%s\n",
		*command, cfg.YAMLPath,
		cfg.Secrets.PostgresHost, cfg.Secrets.PostgresPort, cfg.Postgres.Database)
	slog.Info("migrate loaded yaml", "path", cfg.YAMLPath)

	if err := run(*command, *arg, *migrationsPath, cfg); err != nil {
		exitErr(err, cfg.Secrets.PostgresPassword)
	}
}

func run(command, arg, path string, cfg *config.Config) error {
	dsn := postgresDSN(cfg)
	source, cleanup, err := migrationSource(path, command, arg, dsn, cfg)
	if err != nil {
		return err
	}
	defer cleanup()

	m, err := migrate.New(source, dsn)
	if err != nil {
		return err
	}
	defer func() { _, _ = m.Close() }()

	switch command {
	case "up":
		return ignoreNoChange(m.Up())
	case "down":
		if steps, ok := parseInt(arg); ok {
			return ignoreNoChange(m.Steps(-steps))
		}
		return ignoreNoChange(m.Down())
	case "goto":
		v, ok := parseInt(arg)
		if !ok {
			usageAndExit()
		}
		return ignoreNoChange(m.Migrate(uint(v)))
	case "version":
		v, dirty, err := m.Version()
		if err == migrate.ErrNilVersion {
			fmt.Println("version=0 dirty=false")
			return nil
		}
		if err != nil {
			return err
		}
		fmt.Printf("version=%d dirty=%t\n", v, dirty)
		return nil
	case "force":
		v, ok := parseInt(arg)
		if !ok {
			usageAndExit()
		}
		return m.Force(v)
	default:
		usageAndExit()
		return nil
	}
}

func postgresDSN(cfg *config.Config) string {
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.Secrets.PostgresUser, cfg.Secrets.PostgresPassword),
		Host:   net.JoinHostPort(cfg.Secrets.PostgresHost, cfg.Secrets.PostgresPort),
		Path:   "/" + cfg.Postgres.Database,
	}
	q := url.Values{}
	q.Set("sslmode", cfg.Postgres.SSLMode)
	u.RawQuery = q.Encode()
	return u.String()
}

func usageAndExit() {
	fmt.Fprintln(os.Stderr, "Usage: go run ./cmd/migrate -cmd <up|down|goto|version|force> [-arg N] [-path file://migrations]")
	os.Exit(2)
}

func exitErr(err error, password string) {
	msg := err.Error()
	if password != "" {
		msg = strings.ReplaceAll(msg, password, "***")
		msg = strings.ReplaceAll(msg, url.QueryEscape(password), "***")
	}
	msg = redactSecret(msg)
	fmt.Fprintf(os.Stderr, "Migration error: %s\n", msg)
	os.Exit(1)
}

func ignoreNoChange(err error) error {
	if err == migrate.ErrNoChange {
		return nil
	}
	return err
}

func parseInt(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	i, err := strconv.Atoi(s)
	return i, err == nil
}
