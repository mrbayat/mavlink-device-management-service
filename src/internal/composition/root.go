package composition

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	appcert "mavlink-device-management-service/internal/application/cert"
	appgrant "mavlink-device-management-service/internal/application/grant"
	appidentity "mavlink-device-management-service/internal/application/identity"
	"mavlink-device-management-service/internal/config"
	"mavlink-device-management-service/internal/infrastructure/cache/redis"
	"mavlink-device-management-service/internal/infrastructure/messaging/kafka"
	"mavlink-device-management-service/internal/infrastructure/persistence/postgres"
	"mavlink-device-management-service/internal/presentation/http/handler"
	"mavlink-device-management-service/internal/presentation/http/response"
	"mavlink-device-management-service/internal/presentation/http/router"
)

// Root holds the HTTP server and infrastructure closers.
type Root struct {
	Cfg    *config.Config
	Server *http.Server

	redis *redis.Client
	pg    *postgres.Pool
	kafka *kafka.Client
}

// Build connects Redis, PostgreSQL, then Kafka if enabled, then builds Gin.
func Build(cfg *config.Config) (*Root, error) {
	r := &Root{Cfg: cfg}
	if err := r.initRedis(); err != nil {
		return nil, err
	}
	if err := r.initPostgres(); err != nil {
		r.CloseInfra()
		return nil, err
	}
	if err := r.initKafka(); err != nil {
		r.CloseInfra()
		return nil, err
	}
	resp := response.New()
	idRepo := postgres.NewIdentityRepository(r.pg)
	grantRepo := postgres.NewGrantRepository(r.pg)
	identities := handler.NewIdentities(appidentity.NewService(idRepo), resp, cfg.List)
	grants := handler.NewGrants(appgrant.NewService(idRepo, grantRepo), resp, cfg.List)
	certs := handler.NewCerts(appcert.NewIssuer(), resp)
	r.Server = &http.Server{
		Addr: fmt.Sprintf(":%d", cfg.Server.InternalPort),
		Handler: router.New(router.Handlers{
			Health:     handler.NewHealth(r.pg.Ping, resp),
			Identities: identities,
			Grants:     grants,
			Certs:      certs,
		}, cfg.Server.RunMode),
	}
	return r, nil
}

func (r *Root) initRedis() error {
	slog.Info("redis connecting", "host", r.Cfg.Secrets.RedisHost, "port", r.Cfg.Secrets.RedisPort)
	c, err := redis.Open(r.Cfg)
	if err != nil {
		return r.fail("redis", err)
	}
	r.redis = c
	slog.Info("redis connected", "host", r.Cfg.Secrets.RedisHost, "port", r.Cfg.Secrets.RedisPort)
	return nil
}

func (r *Root) initPostgres() error {
	slog.Info("postgres connecting", "host", r.Cfg.Secrets.PostgresHost, "database", r.Cfg.Postgres.Database)
	p, err := postgres.Open(r.Cfg)
	if err != nil {
		return r.fail("postgres", err)
	}
	r.pg = p
	slog.Info("postgres connected", "host", r.Cfg.Secrets.PostgresHost, "database", r.Cfg.Postgres.Database)
	return nil
}

func (r *Root) initKafka() error {
	if !r.Cfg.Kafka.Enabled {
		return nil
	}
	slog.Info("kafka connecting", "brokers", r.Cfg.Secrets.KafkaBrokers)
	c, err := kafka.Open(r.Cfg)
	if err != nil {
		return r.fail("kafka", err)
	}
	r.kafka = c
	slog.Info("kafka connected", "brokers", r.Cfg.Secrets.KafkaBrokers)
	return nil
}

// CloseInfra closes Kafka, Redis, and the pool. HTTP is closed by the caller.
func (r *Root) CloseInfra() {
	if r.kafka != nil {
		_ = r.kafka.Close()
		r.kafka = nil
	}
	if r.redis != nil {
		_ = r.redis.Close()
		r.redis = nil
	}
	if r.pg != nil {
		r.pg.Close()
		r.pg = nil
	}
}

func (r *Root) fail(kind string, err error) error {
	s := err.Error()
	for _, secret := range []string{r.Cfg.Secrets.PostgresPassword, r.Cfg.Secrets.RedisPassword, r.Cfg.Secrets.KafkaPassword} {
		if secret != "" {
			s = strings.ReplaceAll(s, secret, "***")
		}
	}
	return fmt.Errorf("%s: %s", kind, s)
}
