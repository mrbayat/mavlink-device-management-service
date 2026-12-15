package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// maxSoftwarePackageUploadBytes is the hard ceiling for package uploads (10 MiB).
const maxSoftwarePackageUploadBytes = 10 * 1024 * 1024

// Config is non-secret YAML plus secrets from the environment.
type Config struct {
	YAMLPath           string                   `yaml:"-"`
	Server             ServerConfig             `yaml:"server"`
	Identity           IdentityConfig           `yaml:"identity"`
	Redis              RedisConfig              `yaml:"redis"`
	Kafka              KafkaConfig              `yaml:"kafka"`
	Postgres           PostgresConfig           `yaml:"postgres"`
	List               ListConfig               `yaml:"list"`
	Log                LogConfig                `yaml:"log"`
	Outbox             OutboxConfig             `yaml:"outbox"`
	Presence           PresenceConfig           `yaml:"presence"`
	Scheduler          SchedulerConfig          `yaml:"scheduler"`
	Auth               AuthConfig               `yaml:"auth"`
	SoftwarePackages   SoftwarePackagesConfig   `yaml:"software_packages"`
	ConnectionPackages ConnectionPackagesConfig `yaml:"connection_packages"`
	DMLinks            DMLinksConfig            `yaml:"dm_links"`
	Socket             SocketConfig             `yaml:"socket"`
	Secrets            Secrets                  `yaml:"-"`
}

// SocketConfig toggles the Socket.IO endpoint on the Management HTTP server.
type SocketConfig struct {
	Enabled           bool                     `yaml:"enabled"`
	Path              string                   `yaml:"path"`
	Adapter           SocketAdapterConfig      `yaml:"adapter"`
	HeartbeatInterval Duration                 `yaml:"heartbeat_interval"`
	UserPresence      SocketUserPresenceConfig `yaml:"user_presence"`
}

// SocketAdapterConfig is Redis pub/sub adapter settings for multi-instance Socket.IO.
type SocketAdapterConfig struct {
	Key string `yaml:"key"`
}

// SocketUserPresenceConfig is Redis-backed operator online presence and activity touch.
type SocketUserPresenceConfig struct {
	RedisKeyPrefix        string   `yaml:"redis_key_prefix"`
	RedisTTL              Duration `yaml:"redis_ttl"`
	ActivityTouchInterval Duration `yaml:"activity_touch_interval"`
}

// SchedulerConfig tunes the in-process job poll loop.
type SchedulerConfig struct {
	Enabled           bool     `yaml:"enabled"`
	PollInterval      Duration `yaml:"poll_interval"`
	BatchSize         int      `yaml:"batch_size"`
	MaxConcurrentJobs int      `yaml:"max_concurrent_jobs"`
	LockGrace         Duration `yaml:"lock_grace"`
	LockKeyPrefix     string   `yaml:"lock_key_prefix"`
}

// DMLinksConfig holds package-serial defaults used when generating agent.yaml.
type DMLinksConfig struct {
	PackageSerial DMLinkPackageSerialConfig `yaml:"package_serial"`
}

// DMLinkPackageSerialConfig is the placeholder serial link written into connection packages.
// The Pi install.sh rewrites device from the OS; baud stays this default.
type DMLinkPackageSerialConfig struct {
	Mode   string `yaml:"mode"`
	Device string `yaml:"device"`
	Baud   int    `yaml:"baud"`
}

// PresenceConfig is the Kafka consumer for router presence connection events.
type PresenceConfig struct {
	Topic     string            `yaml:"topic"`
	GroupID   string            `yaml:"group_id"`
	RedisKeys PresenceRedisKeys `yaml:"redis_keys"`
}

// PresenceRedisKeys are Redis key prefixes shared with the Router presence writer.
type PresenceRedisKeys struct {
	RouterPrefix string `yaml:"router_prefix"`
}

// SoftwarePackagesConfig is upload limits for installable Agent/GCS packages.
type SoftwarePackagesConfig struct {
	MaxUploadBytes int64 `yaml:"max_upload_bytes"`
}

// ConnectionPackagesConfig is download-link base URL, Redis token TTL, and packaged YAML layouts.
type ConnectionPackagesConfig struct {
	DownloadURLBase  string                    `yaml:"download_url_base"`
	DownloadTokenTTL Duration                  `yaml:"download_token_ttl"`
	Agent            AgentPackageConfig        `yaml:"agent"`
	GCSConnector     GCSConnectorPackageConfig `yaml:"gcs_connector"`
	Video            VideoPackageConfig        `yaml:"video"`
}

// Accepted range of connection_packages.video.bitrate_bps; the package builder
// (application/connection) enforces the same range when it writes video.yaml.
const (
	videoMinBitrateBPS = 250_000
	videoMaxBitrateBPS = 8_000_000
)

// VideoPackageConfig says where devices reach the Video Service. When enabled,
// packages include video.yaml (agent) and connector-video.yaml (ground station).
type VideoPackageConfig struct {
	Enabled bool `yaml:"enabled"`
	// Host is the Video Service host; empty means the router address from system settings.
	Host      string `yaml:"host"`
	SRTPort   int    `yaml:"srt_port"`
	TokenPort int    `yaml:"token_port"`
	WHEPPort  int    `yaml:"whep_port"`
	// BitrateBPS is the encoder target bitrate on the Pi. 0 or absent means the default.
	BitrateBPS int `yaml:"bitrate_bps"`
	// AdaptiveBitrate lets the Pi lower the bitrate on a weak link (agent 0.2.4 and later).
	AdaptiveBitrate bool `yaml:"adaptive_bitrate"`
}

// AgentPackageConfig is the Linux cert paths and agent binary name written into the package.
type AgentPackageConfig struct {
	CAFile                string `yaml:"ca_file"`
	CertFile              string `yaml:"cert_file"`
	KeyFile               string `yaml:"key_file"`
	BinaryFilenamePattern string `yaml:"binary_filename_pattern"`
}

// GCSConnectorPackageConfig is the Windows ProgramData layout and binary name written into the package.
type GCSConnectorPackageConfig struct {
	DataDir               string `yaml:"data_dir"`
	CAFile                string `yaml:"ca_file"`
	CertFile              string `yaml:"cert_file"`
	KeyFile               string `yaml:"key_file"`
	BinaryFilenamePattern string `yaml:"binary_filename_pattern"`
}

// AuthConfig is login password, lockout, JWT, cookie, and refresh policy.
type AuthConfig struct {
	Password AuthPasswordConfig `yaml:"password"`
	Lockout  AuthLockoutConfig  `yaml:"lockout"`
	JWT      AuthJWTConfig      `yaml:"jwt"`
	Cookie   AuthCookieConfig   `yaml:"cookie"`
	Refresh  AuthRefreshConfig  `yaml:"refresh"`
}

// AuthRefreshConfig is rotation grace, family theft detection, and successor key id.
type AuthRefreshConfig struct {
	Policy         string   `yaml:"policy"`
	Grace          Duration `yaml:"grace"`
	ReplayCacheTTL Duration `yaml:"replay_cache_ttl"`
	FamilyMaxAge   Duration `yaml:"family_max_age"`
	AbuseThreshold int      `yaml:"abuse_threshold"`
	SessionBinding string   `yaml:"session_binding"`
	SuccessorKeyID string   `yaml:"successor_key_id"`
}

// AuthPasswordConfig is password length and Argon2id cost.
type AuthPasswordConfig struct {
	MaxLength int              `yaml:"max_length"`
	Argon2    AuthArgon2Config `yaml:"argon2"`
}

// AuthArgon2Config is the Argon2id cost for new hashes.
type AuthArgon2Config struct {
	MemoryKiB   int `yaml:"memory_kib"`
	Iterations  int `yaml:"iterations"`
	Parallelism int `yaml:"parallelism"`
	SaltLength  int `yaml:"salt_length"`
	KeyLength   int `yaml:"key_length"`
}

// AuthLockoutConfig is consecutive login-failure lockout.
type AuthLockoutConfig struct {
	FailureThreshold int      `yaml:"failure_threshold"`
	Duration         Duration `yaml:"duration"`
}

// AuthJWTConfig is ES256 access and refresh token policy.
type AuthJWTConfig struct {
	Issuer     string   `yaml:"issuer"`
	Audience   string   `yaml:"audience"`
	AccessTTL  Duration `yaml:"access_ttl"`
	RefreshTTL Duration `yaml:"refresh_ttl"`
}

// AuthCookieConfig is the browser cookies that carry the JWTs.
// HttpOnly and SameSite=Strict are fixed in the cookie writer, not configured here.
type AuthCookieConfig struct {
	AccessName  string `yaml:"access_name"`
	RefreshName string `yaml:"refresh_name"`
	AccessPath  string `yaml:"access_path"`
	RefreshPath string `yaml:"refresh_path"`
	Domain      string `yaml:"domain"`
	Secure      bool   `yaml:"secure"`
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
	Database          string   `yaml:"database"`
	SSLMode           string   `yaml:"sslmode"`
	MaxConns          int      `yaml:"max_conns"`
	MinConns          int      `yaml:"min_conns"`
	MaxConnLifetime   Duration `yaml:"max_conn_lifetime"`
	MaxConnIdleTime   Duration `yaml:"max_conn_idle_time"`
	HealthCheckPeriod Duration `yaml:"health_check_period"`
	ConnectTimeout    Duration `yaml:"connect_timeout"`
	ApplicationName   string   `yaml:"application_name"`
}

// ListConfig is list pagination for management collection endpoints.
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
	EventVersion int      `yaml:"event_version"`
	PolicyTopic  string   `yaml:"policy_topic"`
	PollInterval Duration `yaml:"poll_interval"`
}

// Secrets are read from the environment and never written to YAML.
type Secrets struct {
	PostgresHost           string
	PostgresPort           string
	PostgresUser           string
	PostgresPassword       string
	RedisHost              string
	RedisPort              string
	RedisDB                string
	RedisPassword          string
	KafkaBrokers           string
	KafkaUsername          string
	KafkaPassword          string
	JWTSigningKeyPEM       string
	JWTKeyID               string
	JWTSuccessorKey        string
	SuperadminPassword     string
	SystemSettingsEncKey   string
	SystemSettingsEncKeyID string
	RouterAddress          string
	RouterPort             string
}

func loadSecrets() Secrets {
	db := strings.TrimSpace(os.Getenv("REDIS_DB"))
	if db == "" {
		db = "0"
	}
	return Secrets{
		PostgresHost:           strings.TrimSpace(os.Getenv("POSTGRES_HOST")),
		PostgresPort:           strings.TrimSpace(os.Getenv("POSTGRES_PORT")),
		PostgresUser:           strings.TrimSpace(os.Getenv("POSTGRES_USER")),
		PostgresPassword:       os.Getenv("POSTGRES_PASSWORD"),
		RedisHost:              strings.TrimSpace(os.Getenv("REDIS_HOST")),
		RedisPort:              strings.TrimSpace(os.Getenv("REDIS_PORT")),
		RedisDB:                db,
		RedisPassword:          os.Getenv("REDIS_PASSWORD"),
		KafkaBrokers:           strings.TrimSpace(os.Getenv("KAFKA_BROKERS")),
		KafkaUsername:          strings.TrimSpace(os.Getenv("KAFKA_USERNAME")),
		KafkaPassword:          os.Getenv("KAFKA_PASSWORD"),
		JWTSigningKeyPEM:       os.Getenv("JWT_SIGNING_KEY_PEM"),
		JWTKeyID:               strings.TrimSpace(os.Getenv("JWT_KEY_ID")),
		JWTSuccessorKey:        strings.TrimSpace(os.Getenv("JWT_SUCCESSOR_KEY")),
		SuperadminPassword:     os.Getenv("SUPERADMIN_PASSWORD"),
		SystemSettingsEncKey:   strings.TrimSpace(os.Getenv("SYSTEM_SETTINGS_ENC_KEY")),
		SystemSettingsEncKeyID: strings.TrimSpace(os.Getenv("SYSTEM_SETTINGS_ENC_KEY_ID")),
		RouterAddress:          strings.TrimSpace(os.Getenv("ROUTER_ADDRESS")),
		RouterPort:             strings.TrimSpace(os.Getenv("ROUTER_PORT")),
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
		v.requireString("presence.topic", c.Presence.Topic)
		v.requireString("presence.group_id", c.Presence.GroupID)
		v.requireString("presence.redis_keys.router_prefix", c.Presence.RedisKeys.RouterPrefix)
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

	if c.SoftwarePackages.MaxUploadBytes < 1 {
		v.add("software_packages.max_upload_bytes must be >= 1, got %d", c.SoftwarePackages.MaxUploadBytes)
	}
	if c.SoftwarePackages.MaxUploadBytes > maxSoftwarePackageUploadBytes {
		v.add("software_packages.max_upload_bytes must be <= %d, got %d",
			maxSoftwarePackageUploadBytes, c.SoftwarePackages.MaxUploadBytes)
	}
	v.requireAbsoluteHTTPURL("connection_packages.download_url_base", c.ConnectionPackages.DownloadURLBase)
	v.requireDuration("connection_packages.download_token_ttl", c.ConnectionPackages.DownloadTokenTTL)
	v.requireString("connection_packages.agent.ca_file", c.ConnectionPackages.Agent.CAFile)
	v.requireString("connection_packages.agent.cert_file", c.ConnectionPackages.Agent.CertFile)
	v.requireString("connection_packages.agent.key_file", c.ConnectionPackages.Agent.KeyFile)
	v.requireBinaryFilenamePattern(
		"connection_packages.agent.binary_filename_pattern",
		c.ConnectionPackages.Agent.BinaryFilenamePattern,
	)
	v.requireString("connection_packages.gcs_connector.data_dir", c.ConnectionPackages.GCSConnector.DataDir)
	v.requireString("connection_packages.gcs_connector.ca_file", c.ConnectionPackages.GCSConnector.CAFile)
	v.requireString("connection_packages.gcs_connector.cert_file", c.ConnectionPackages.GCSConnector.CertFile)
	v.requireString("connection_packages.gcs_connector.key_file", c.ConnectionPackages.GCSConnector.KeyFile)
	v.requireBinaryFilenamePattern(
		"connection_packages.gcs_connector.binary_filename_pattern",
		c.ConnectionPackages.GCSConnector.BinaryFilenamePattern,
	)
	if c.ConnectionPackages.Video.Enabled {
		for _, p := range []struct {
			key  string
			port int
		}{
			{"connection_packages.video.srt_port", c.ConnectionPackages.Video.SRTPort},
			{"connection_packages.video.token_port", c.ConnectionPackages.Video.TokenPort},
			{"connection_packages.video.whep_port", c.ConnectionPackages.Video.WHEPPort},
		} {
			if p.port < 1 || p.port > 65535 {
				v.add("%s must be between 1 and 65535, got %d", p.key, p.port)
			}
		}
		if b := c.ConnectionPackages.Video.BitrateBPS; b != 0 && (b < videoMinBitrateBPS || b > videoMaxBitrateBPS) {
			v.add("connection_packages.video.bitrate_bps must be 0 (default) or between %d and %d, got %d",
				videoMinBitrateBPS, videoMaxBitrateBPS, b)
		}
	}

	v.requireString("dm_links.package_serial.mode", c.DMLinks.PackageSerial.Mode)
	v.requireString("dm_links.package_serial.device", c.DMLinks.PackageSerial.Device)
	if c.DMLinks.PackageSerial.Baud < 1 || c.DMLinks.PackageSerial.Baud > 4_000_000 {
		v.add("dm_links.package_serial.baud must be between 1 and 4000000, got %d", c.DMLinks.PackageSerial.Baud)
	}

	if c.Socket.Enabled {
		path := strings.TrimSpace(c.Socket.Path)
		if path != "/socket.io" {
			v.add("socket.path must be %q when socket.enabled is true, got %q", "/socket.io", c.Socket.Path)
		}
		v.requireString("socket.adapter.key", c.Socket.Adapter.Key)
		v.requireDuration("socket.heartbeat_interval", c.Socket.HeartbeatInterval)
		v.requireString("socket.user_presence.redis_key_prefix", c.Socket.UserPresence.RedisKeyPrefix)
		v.requireDuration("socket.user_presence.redis_ttl", c.Socket.UserPresence.RedisTTL)
		v.requireDuration("socket.user_presence.activity_touch_interval", c.Socket.UserPresence.ActivityTouchInterval)
		if c.Socket.UserPresence.RedisTTL.Duration() > 0 && c.Socket.UserPresence.RedisTTL.Duration() < 60*time.Second {
			v.add("socket.user_presence.redis_ttl must be >= 60s when socket.enabled is true, got %s", c.Socket.UserPresence.RedisTTL.Duration())
		}
	}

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
		if c.Outbox.EventVersion < 1 {
			v.add("outbox.event_version must be >= 1, got %d", c.Outbox.EventVersion)
		}
		v.requireString("outbox.policy_topic", c.Outbox.PolicyTopic)
		v.requireDuration("outbox.poll_interval", c.Outbox.PollInterval)
	}

	if c.Scheduler.Enabled {
		v.requireDuration("scheduler.poll_interval", c.Scheduler.PollInterval)
		v.requireDuration("scheduler.lock_grace", c.Scheduler.LockGrace)
		v.requireString("scheduler.lock_key_prefix", c.Scheduler.LockKeyPrefix)
		if c.Scheduler.BatchSize <= 0 {
			v.add("scheduler.batch_size must be positive, got %d", c.Scheduler.BatchSize)
		}
		if c.Scheduler.MaxConcurrentJobs <= 0 {
			v.add("scheduler.max_concurrent_jobs must be positive, got %d", c.Scheduler.MaxConcurrentJobs)
		}
	}

	switch strings.ToLower(strings.TrimSpace(c.Log.Level)) {
	case "debug", "info", "warn", "error":
	default:
		v.add("log.level is invalid")
	}

	if c.Auth.Password.MaxLength < 1 || c.Auth.Password.MaxLength > 128 {
		v.add("auth.password.max_length must be between 1 and 128, got %d", c.Auth.Password.MaxLength)
	}
	if c.Auth.Password.Argon2.MemoryKiB < 8192 || c.Auth.Password.Argon2.MemoryKiB > 1<<20 {
		v.add("auth.password.argon2.memory_kib must be between 8192 and 1048576, got %d", c.Auth.Password.Argon2.MemoryKiB)
	}
	if c.Auth.Password.Argon2.Iterations < 2 || c.Auth.Password.Argon2.Iterations > 10 {
		v.add("auth.password.argon2.iterations must be between 2 and 10, got %d", c.Auth.Password.Argon2.Iterations)
	}
	if c.Auth.Password.Argon2.Parallelism < 1 || c.Auth.Password.Argon2.Parallelism > 16 {
		v.add("auth.password.argon2.parallelism must be between 1 and 16, got %d", c.Auth.Password.Argon2.Parallelism)
	}
	if c.Auth.Password.Argon2.SaltLength < 16 || c.Auth.Password.Argon2.SaltLength > 64 {
		v.add("auth.password.argon2.salt_length must be between 16 and 64, got %d", c.Auth.Password.Argon2.SaltLength)
	}
	if c.Auth.Password.Argon2.KeyLength < 16 || c.Auth.Password.Argon2.KeyLength > 64 {
		v.add("auth.password.argon2.key_length must be between 16 and 64, got %d", c.Auth.Password.Argon2.KeyLength)
	}
	if c.Auth.Lockout.FailureThreshold < 1 {
		v.add("auth.lockout.failure_threshold must be >= 1, got %d", c.Auth.Lockout.FailureThreshold)
	}
	v.requireDuration("auth.lockout.duration", c.Auth.Lockout.Duration)
	v.requireString("auth.jwt.issuer", c.Auth.JWT.Issuer)
	v.requireString("auth.jwt.audience", c.Auth.JWT.Audience)
	v.requireDuration("auth.jwt.access_ttl", c.Auth.JWT.AccessTTL)
	if c.Auth.JWT.RefreshTTL.Duration() <= c.Auth.JWT.AccessTTL.Duration() {
		v.add("auth.jwt.refresh_ttl must be greater than access_ttl")
	}
	v.requireString("auth.cookie.access_name", c.Auth.Cookie.AccessName)
	v.requireString("auth.cookie.refresh_name", c.Auth.Cookie.RefreshName)
	if strings.TrimSpace(c.Auth.Cookie.AccessName) != "" &&
		strings.TrimSpace(c.Auth.Cookie.AccessName) == strings.TrimSpace(c.Auth.Cookie.RefreshName) {
		v.add("auth.cookie.access_name and refresh_name must differ")
	}
	v.requireString("auth.cookie.access_path", c.Auth.Cookie.AccessPath)
	v.requireString("auth.cookie.refresh_path", c.Auth.Cookie.RefreshPath)
	if env != "local" && !c.Auth.Cookie.Secure {
		v.add("auth.cookie.secure must be true when APP_ENV is not local")
	}
	policy := strings.ToLower(strings.TrimSpace(c.Auth.Refresh.Policy))
	if policy != "family" && policy != "off" {
		v.add("auth.refresh.policy must be family or off")
	}
	v.requireDuration("auth.refresh.grace", c.Auth.Refresh.Grace)
	v.requireDuration("auth.refresh.replay_cache_ttl", c.Auth.Refresh.ReplayCacheTTL)
	if c.Auth.Refresh.Grace.Duration() > 0 && c.Auth.Refresh.ReplayCacheTTL.Duration() > 0 &&
		c.Auth.Refresh.Grace.Duration() > c.Auth.Refresh.ReplayCacheTTL.Duration() {
		v.add("auth.refresh.grace must be <= replay_cache_ttl")
	}
	if policy == "family" {
		v.requireDuration("auth.refresh.family_max_age", c.Auth.Refresh.FamilyMaxAge)
		if c.Auth.Refresh.AbuseThreshold < 2 {
			v.add("auth.refresh.abuse_threshold must be >= 2 when policy is family, got %d", c.Auth.Refresh.AbuseThreshold)
		}
	}
	switch strings.ToLower(strings.TrimSpace(c.Auth.Refresh.SessionBinding)) {
	case "off", "log", "enforce":
	default:
		v.add("auth.refresh.session_binding must be off, log, or enforce")
	}
	v.requireString("auth.refresh.successor_key_id", c.Auth.Refresh.SuccessorKeyID)
	v.requireString("JWT_SIGNING_KEY_PEM", c.Secrets.JWTSigningKeyPEM)
	v.requireString("JWT_KEY_ID", c.Secrets.JWTKeyID)
	v.requireString("JWT_SUCCESSOR_KEY", c.Secrets.JWTSuccessorKey)
	v.requireString("SYSTEM_SETTINGS_ENC_KEY", c.Secrets.SystemSettingsEncKey)
	v.requireString("SYSTEM_SETTINGS_ENC_KEY_ID", c.Secrets.SystemSettingsEncKeyID)
	v.requireString("ROUTER_ADDRESS", c.Secrets.RouterAddress)
	v.requireSecretPort("ROUTER_PORT", c.Secrets.RouterPort)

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

func (p *problems) requireBinaryFilenamePattern(name, value string) {
	raw := strings.TrimSpace(value)
	switch {
	case raw == "":
		p.add("%s must not be empty", name)
	case !strings.Contains(raw, "{version}"):
		p.add("%s must contain {version}", name)
	}
}

func (p *problems) requireAbsoluteHTTPURL(name, value string) {
	raw := strings.TrimSpace(value)
	if raw == "" {
		p.add("%s must not be empty", name)
		return
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		p.add("%s must be an absolute http(s) URL", name)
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
