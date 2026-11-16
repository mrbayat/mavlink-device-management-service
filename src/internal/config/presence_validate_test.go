package config

import (
	"strings"
	"testing"
	"time"
)

func TestValidate_PresenceRequiredWhenKafkaEnabled(t *testing.T) {
	t.Parallel()
	cfg := minimalValidConfig()
	cfg.Kafka.Enabled = true
	cfg.Presence.Topic = ""
	cfg.Presence.GroupID = ""
	cfg.Presence.RedisKeys = PresenceRedisKeys{}
	err := cfg.Validate("local")
	if err == nil {
		t.Fatal("expected validation error")
	}
	msg := err.Error()
	for _, want := range []string{
		"presence.topic",
		"presence.group_id",
		"presence.redis_keys.router_prefix",
	} {
		if !strings.Contains(msg, want) {
			t.Fatalf("missing %s in %q", want, msg)
		}
	}
}

func TestValidate_PresenceOptionalWhenKafkaDisabled(t *testing.T) {
	t.Parallel()
	cfg := minimalValidConfig()
	cfg.Kafka.Enabled = false
	cfg.Presence.Topic = ""
	cfg.Presence.GroupID = ""
	if err := cfg.Validate("local"); err != nil {
		t.Fatal(err)
	}
}

func TestValidate_PresenceOK(t *testing.T) {
	t.Parallel()
	cfg := minimalValidConfig()
	cfg.Kafka.Enabled = true
	cfg.Presence.Topic = "mavlink.router.presence.events"
	cfg.Presence.GroupID = "mavlink-device-management-presence"
	cfg.Presence.RedisKeys = PresenceRedisKeys{
		RouterPrefix: "presence:router:",
	}
	if err := cfg.Validate("local"); err != nil {
		t.Fatal(err)
	}
}

func minimalValidConfig() *Config {
	d := mustDuration
	return &Config{
		Server: ServerConfig{
			InternalPort:    8080,
			RunMode:         "debug",
			ShutdownTimeout: d("10s"),
		},
		Identity: IdentityConfig{ServiceName: "mavlink-device-management-service", Environment: "local"},
		Redis: RedisConfig{
			DialTimeout:  d("5s"),
			ReadTimeout:  d("3s"),
			WriteTimeout: d("3s"),
			PoolSize:     10,
			MaxRetries:   3,
		},
		Kafka: KafkaConfig{Enabled: false, DialTimeout: d("5s")},
		Postgres: PostgresConfig{
			Database:          "mavlink_device_management",
			SSLMode:           "disable",
			MaxConns:          10,
			MinConns:          1,
			MaxConnLifetime:   d("30m"),
			MaxConnIdleTime:   d("5m"),
			HealthCheckPeriod: d("30s"),
			ConnectTimeout:    d("5s"),
			ApplicationName:   "mavlink-device-management-service",
		},
		List: ListConfig{DefaultLimit: 50, MaxLimit: 100, DefaultPage: 1},
		Log:  LogConfig{Level: "info"},
		Outbox: OutboxConfig{
			Enabled:      true,
			RelayEnabled: true,
			EventVersion: 1,
			PolicyTopic:  "mavlink.router.policy.events",
			PollInterval: d("1s"),
		},
		Presence: PresenceConfig{},
		SoftwarePackages: SoftwarePackagesConfig{
			MaxUploadBytes: 10485760,
		},
		ConnectionPackages: ConnectionPackagesConfig{
			DownloadURLBase:  "http://localhost:8080/api/management/v1/connection-packages",
			DownloadTokenTTL: d("1h"),
			Agent: AgentPackageConfig{
				CAFile:                "/etc/mavlink-device-agent/certs/ca.pem",
				CertFile:              "/etc/mavlink-device-agent/certs/client.pem",
				KeyFile:               "/etc/mavlink-device-agent/certs/client.key",
				BinaryFilenamePattern: "mavlink-device-agent-{version}",
			},
			GCSConnector: GCSConnectorPackageConfig{
				DataDir:               `C:\ProgramData\mavlink-device-gcs-connector`,
				CAFile:                "ca.pem",
				CertFile:              "client.pem",
				KeyFile:               "client.key",
				BinaryFilenamePattern: "mavlink-device-gcs-connector-{version}",
			},
		},
		DMLinks: DMLinksConfig{
			PackageSerial: DMLinkPackageSerialConfig{
				Mode:   "serial",
				Device: "/dev/ttyACM0",
				Baud:   115200,
			},
		},
		Socket: SocketConfig{
			Enabled: false,
			Path:    "/socket.io",
			Adapter: SocketAdapterConfig{Key: "mavlink-management-socket.io"},
		},
		Auth: AuthConfig{
			Password: AuthPasswordConfig{
				MaxLength: 128,
				Argon2: AuthArgon2Config{
					MemoryKiB: 65536, Iterations: 3, Parallelism: 4, SaltLength: 16, KeyLength: 32,
				},
			},
			Lockout: AuthLockoutConfig{FailureThreshold: 5, Duration: d("15m")},
			JWT: AuthJWTConfig{
				Issuer: "mavlink-device-management-service", Audience: "mavlink-management",
				AccessTTL: d("15m"), RefreshTTL: d("168h"),
			},
			Cookie: AuthCookieConfig{
				AccessName: "management_access", RefreshName: "management_refresh",
				AccessPath: "/", RefreshPath: "/api/management/v1/auth/refresh", Secure: false,
			},
			Refresh: AuthRefreshConfig{
				Policy: "family", Grace: d("168h"), ReplayCacheTTL: d("168h"),
				FamilyMaxAge: d("720h"), AbuseThreshold: 3, SessionBinding: "enforce",
				SuccessorKeyID: "v1",
			},
		},
		Secrets: Secrets{
			PostgresHost: "127.0.0.1", PostgresPort: "5432", PostgresUser: "u", PostgresPassword: "p",
			RedisHost: "127.0.0.1", RedisPort: "6379", RedisDB: "0",
			KafkaBrokers: "127.0.0.1:9092", KafkaUsername: "u", KafkaPassword: "p",
			JWTSigningKeyPEM: "pem", JWTKeyID: "kid",
			JWTSuccessorKey:        "successor-key",
			SystemSettingsEncKey:   "enc-key",
			SystemSettingsEncKeyID: "v1",
			RouterAddress:          "router.local",
			RouterPort:             "8086",
		},
	}
}

func mustDuration(s string) Duration {
	td, err := time.ParseDuration(s)
	if err != nil {
		panic(err)
	}
	return Duration(td)
}
