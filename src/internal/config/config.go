package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config is non-secret YAML plus secrets from the environment.
type Config struct {
	YAMLPath string         `yaml:"-"`
	Server   ServerConfig   `yaml:"server"`
	Identity IdentityConfig `yaml:"identity"`
	Redis    RedisConfig    `yaml:"redis"`
	Kafka    KafkaConfig    `yaml:"kafka"`
	Postgres PostgresConfig `yaml:"postgres"`
	List     ListConfig     `yaml:"list"`
	Log      LogConfig      `yaml:"log"`
	Outbox   OutboxConfig   `yaml:"outbox"`
	Secrets  Secrets        `yaml:"-"`
}

// ServerConfig is the HTTP listen port and gin run mode.
type ServerConfig struct {
	InternalPort    int      `yaml:"internal_port"`
	RunMode         string   `yaml:"run_mode"`
	ShutdownTimeout Duration `yaml:"shutdown_timeout"`
}

// IdentityConfig must match APP_ENV so the wrong YAML is not treated as current.
type IdentityConfig struct {
	ServiceName string `yaml:"service_name"`
	Environment string `yaml:"environment"`
}

// RedisConfig is pool and timeout tuning; address and password come from the environment.
type RedisConfig struct {
	DialTimeout  Duration `yaml:"dial_timeout"`
	ReadTimeout  Duration `yaml:"read_timeout"`
	WriteTimeout Duration `yaml:"write_timeout"`
	PoolSize     int      `yaml:"pool_size"`
	MaxRetries   int      `yaml:"max_retries"`
}

// KafkaConfig is broker reachability tuning.
type KafkaConfig struct {
	Enabled     bool     `yaml:"enabled"`
	DialTimeout Duration `yaml:"dial_timeout"`
}

// PostgresConfig is a single pool. It has no primary/replica split.
type PostgresConfig struct {
	Database                  string   `yaml:"database"`
	SSLMode                   string   `yaml:"sslmode"`
	MaxConns                  int      `yaml:"max_conns"`
	MinConns                  int      `yaml:"min_conns"`
	MaxConnLifetime           Duration `yaml:"max_conn_lifetime"`
	MaxConnIdleTime           Duration `yaml:"max_conn_idle_time"`
	HealthCheckPeriod         Duration `yaml:"health_check_period"`
	ConnectTimeout            Duration `yaml:"connect_timeout"`
	ApplicationName           string   `yaml:"application_name"`
	DefaultQueryTimeout       Duration `yaml:"default_query_timeout"`
	DefaultTransactionTimeout Duration `yaml:"default_transaction_timeout"`
	LogSlowQueryDuration      Duration `yaml:"log_slow_query_duration"`
	EnableQueryLogging        bool     `yaml:"enable_query_logging"`
	EnablePoolStats           bool     `yaml:"enable_pool_stats"`
}

// ListConfig is list pagination for Identity and Grant.
type ListConfig struct {
	DefaultLimit int `yaml:"default_limit"`
	MaxLimit     int `yaml:"max_limit"`
	DefaultPage  int `yaml:"default_page"`
}

// LogConfig is the slog level name.
type LogConfig struct {
	Level string `yaml:"level"`
}

// OutboxConfig is transactional outbox write and relay tuning.
type OutboxConfig struct {
	Enabled      bool     `yaml:"enabled"`
	RelayEnabled bool     `yaml:"relay_enabled"`
	BatchSize    int      `yaml:"batch_size"`
	EventVersion int      `yaml:"event_version"`
	Topic        string   `yaml:"topic"`
	PolicyTopic  string   `yaml:"policy_topic"`
	PollInterval Duration `yaml:"poll_interval"`
	MaxAttempts  int      `yaml:"max_attempts"`
}

// Secrets are read from the environment and never written to YAML.
type Secrets struct {
	PostgresHost     string
	PostgresPort     string
	PostgresUser     string
	PostgresPassword string
	RedisHost        string
	RedisPort        string
	RedisDB          string
	RedisPassword    string
	KafkaBrokers     string
	KafkaUsername    string
	KafkaPassword    string
}

func loadSecrets() Secrets {
	db := strings.TrimSpace(os.Getenv("REDIS_DB"))
	if db == "" {
		db = "0"
	}
	return Secrets{
		PostgresHost:     strings.TrimSpace(os.Getenv("POSTGRES_HOST")),
		PostgresPort:     strings.TrimSpace(os.Getenv("POSTGRES_PORT")),
		PostgresUser:     strings.TrimSpace(os.Getenv("POSTGRES_USER")),
		PostgresPassword: os.Getenv("POSTGRES_PASSWORD"),
		RedisHost:        strings.TrimSpace(os.Getenv("REDIS_HOST")),
		RedisPort:        strings.TrimSpace(os.Getenv("REDIS_PORT")),
		RedisDB:          db,
		RedisPassword:    os.Getenv("REDIS_PASSWORD"),
		KafkaBrokers:     strings.TrimSpace(os.Getenv("KAFKA_BROKERS")),
		KafkaUsername:    strings.TrimSpace(os.Getenv("KAFKA_USERNAME")),
		KafkaPassword:    os.Getenv("KAFKA_PASSWORD"),
	}
}

// Validate reports every problem at once. env is APP_ENV.
func (c *Config) Validate(env string) error {
	var v problems
	v.requireString("identity.service_name", c.Identity.ServiceName)
	v.requireString("identity.environment", c.Identity.Environment)
	if c.Identity.Environment != "" && c.Identity.Environment != env {
		v.add("identity.environment is %q but APP_ENV is %q — they must match or this process will load another environment's file",
			c.Identity.Environment, env)
	}

	v.requirePort("server.internal_port", c.Server.InternalPort)
	v.requireString("server.run_mode", c.Server.RunMode)
	v.requireDuration("server.shutdown_timeout", c.Server.ShutdownTimeout)

	v.requireDuration("redis.dial_timeout", c.Redis.DialTimeout)
	v.requireDuration("redis.read_timeout", c.Redis.ReadTimeout)
	v.requireDuration("redis.write_timeout", c.Redis.WriteTimeout)
	if c.Redis.PoolSize <= 0 {
		v.add("redis.pool_size must be positive, got %d", c.Redis.PoolSize)
	}
	if c.Redis.MaxRetries < 0 {
		v.add("redis.max_retries must be >= 0, got %d", c.Redis.MaxRetries)
	}

	if c.Kafka.Enabled {
		v.requireDuration("kafka.dial_timeout", c.Kafka.DialTimeout)
		v.requireString("KAFKA_BROKERS", c.Secrets.KafkaBrokers)
		v.requireString("KAFKA_USERNAME", c.Secrets.KafkaUsername)
		v.requireString("KAFKA_PASSWORD", c.Secrets.KafkaPassword)
	}

	v.requireString("postgres.database", c.Postgres.Database)
	v.requireString("postgres.sslmode", c.Postgres.SSLMode)
	v.requireString("postgres.application_name", c.Postgres.ApplicationName)
	if c.Postgres.MaxConns < 1 {
		v.add("postgres.max_conns must be >= 1, got %d", c.Postgres.MaxConns)
	}
	if c.Postgres.MinConns < 0 {
		v.add("postgres.min_conns must be >= 0, got %d", c.Postgres.MinConns)
	}
	if c.Postgres.MinConns >= 0 && c.Postgres.MaxConns >= 1 && c.Postgres.MinConns > c.Postgres.MaxConns {
		v.add("postgres.min_conns (%d) must be <= max_conns (%d)", c.Postgres.MinConns, c.Postgres.MaxConns)
	}
	v.requireDuration("postgres.max_conn_lifetime", c.Postgres.MaxConnLifetime)
	v.requireDuration("postgres.max_conn_idle_time", c.Postgres.MaxConnIdleTime)
	v.requireDuration("postgres.health_check_period", c.Postgres.HealthCheckPeriod)
	v.requireDuration("postgres.connect_timeout", c.Postgres.ConnectTimeout)
	v.requireDuration("postgres.default_query_timeout", c.Postgres.DefaultQueryTimeout)
	v.requireDuration("postgres.default_transaction_timeout", c.Postgres.DefaultTransactionTimeout)
	v.requireDuration("postgres.log_slow_query_duration", c.Postgres.LogSlowQueryDuration)

	if c.List.DefaultPage < 1 {
		v.add("list.default_page must be >= 1, got %d", c.List.DefaultPage)
	}
	if c.List.MaxLimit < 1 {
		v.add("list.max_limit must be >= 1, got %d", c.List.MaxLimit)
	}
	if c.List.DefaultLimit < 0 {
		v.add("list.default_limit must be >= 0, got %d", c.List.DefaultLimit)
	}
	if c.List.MaxLimit >= 1 && c.List.DefaultLimit > c.List.MaxLimit {
		v.add("list.default_limit (%d) must be <= max_limit (%d)", c.List.DefaultLimit, c.List.MaxLimit)
	}

	if c.Outbox.Enabled {
		if c.Outbox.BatchSize < 1 {
			v.add("outbox.batch_size must be >= 1, got %d", c.Outbox.BatchSize)
		}
		if c.Outbox.MaxAttempts < 1 {
			v.add("outbox.max_attempts must be >= 1, got %d", c.Outbox.MaxAttempts)
		}
		if c.Outbox.EventVersion < 1 {
			v.add("outbox.event_version must be >= 1, got %d", c.Outbox.EventVersion)
		}
		v.requireString("outbox.topic", c.Outbox.Topic)
		v.requireString("outbox.policy_topic", c.Outbox.PolicyTopic)
		v.requireDuration("outbox.poll_interval", c.Outbox.PollInterval)
	}

	switch strings.ToLower(strings.TrimSpace(c.Log.Level)) {
	case "debug", "info", "warn", "error":
	default:
		v.add("log.level is invalid")
	}

	v.requireString("POSTGRES_HOST", c.Secrets.PostgresHost)
	v.requireSecretPort("POSTGRES_PORT", c.Secrets.PostgresPort)
	v.requireString("POSTGRES_USER", c.Secrets.PostgresUser)
	v.requireString("POSTGRES_PASSWORD", c.Secrets.PostgresPassword)
	v.requireString("REDIS_HOST", c.Secrets.RedisHost)
	v.requireSecretPort("REDIS_PORT", c.Secrets.RedisPort)
	v.requireRedisDB("REDIS_DB", c.Secrets.RedisDB)

	return v.err()
}

type problems []string

func (p *problems) add(format string, args ...any) {
	*p = append(*p, fmt.Sprintf(format, args...))
}

func (p *problems) requireString(name, value string) {
	if strings.TrimSpace(value) == "" {
		p.add("%s must not be empty", name)
	}
}

func (p *problems) requireDuration(name string, d Duration) {
	if d.Duration() <= 0 {
		p.add("%s must be a positive duration", name)
	}
}

func (p *problems) requirePort(name string, port int) {
	if port < 1 || port > 65535 {
		p.add("%s must be a TCP port in 1–65535, got %d", name, port)
	}
}

func (p *problems) requireSecretPort(name, value string) {
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		p.add("%s %q is not an integer", name, value)
		return
	}
	p.requirePort(name, n)
}

func (p *problems) requireRedisDB(name, value string) {
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		p.add("%s %q is not an integer", name, value)
		return
	}
	if n < 0 {
		p.add("%s must be >= 0, got %d", name, n)
	}
}

func (p problems) err() error {
	if len(p) == 0 {
		return nil
	}
	return errors.New(strings.Join(p, "\n"))
}
