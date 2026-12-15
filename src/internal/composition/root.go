package composition

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	appauth "mavlink-device-management-service/internal/application/auth"
	appcert "mavlink-device-management-service/internal/application/cert"
	appchangepassword "mavlink-device-management-service/internal/application/changepassword"
	appconnection "mavlink-device-management-service/internal/application/connection"
	appcreateuser "mavlink-device-management-service/internal/application/createuser"
	appdmlink "mavlink-device-management-service/internal/application/dmlink"
	appdrone "mavlink-device-management-service/internal/application/drone"
	appdronetype "mavlink-device-management-service/internal/application/dronetype"
	appgcscontroller "mavlink-device-management-service/internal/application/gcscontroller"
	applistroles "mavlink-device-management-service/internal/application/listroles"
	applistusers "mavlink-device-management-service/internal/application/listusers"
	applogout "mavlink-device-management-service/internal/application/logout"
	apppolicy "mavlink-device-management-service/internal/application/policy"
	apppresence "mavlink-device-management-service/internal/application/presence"
	apprefresh "mavlink-device-management-service/internal/application/refresh"
	apprunner "mavlink-device-management-service/internal/application/runner"
	appscheduler "mavlink-device-management-service/internal/application/scheduler"
	appsetpassword "mavlink-device-management-service/internal/application/setpassword"
	appsoftwarepackage "mavlink-device-management-service/internal/application/softwarepackage"
	appsystemsettings "mavlink-device-management-service/internal/application/systemsettings"
	appuserpresence "mavlink-device-management-service/internal/application/userpresence"
	appuserstatus "mavlink-device-management-service/internal/application/userstatus"
	"mavlink-device-management-service/internal/config"
	domjob "mavlink-device-management-service/internal/domain/job"
	"mavlink-device-management-service/internal/domain/port"
	"mavlink-device-management-service/internal/domain/refreshtoken"
	"mavlink-device-management-service/internal/infrastructure/cache/redis"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
	appjwt "mavlink-device-management-service/internal/infrastructure/jwt"
	"mavlink-device-management-service/internal/infrastructure/messaging/kafka"
	"mavlink-device-management-service/internal/infrastructure/outbox"
	"mavlink-device-management-service/internal/infrastructure/persistence/postgres"
	pgconnection "mavlink-device-management-service/internal/infrastructure/persistence/postgres/connection"
	pgconnectionpackage "mavlink-device-management-service/internal/infrastructure/persistence/postgres/connection_package"
	pgdmlink "mavlink-device-management-service/internal/infrastructure/persistence/postgres/dm_link"
	pgdrone "mavlink-device-management-service/internal/infrastructure/persistence/postgres/drone"
	pgdronetype "mavlink-device-management-service/internal/infrastructure/persistence/postgres/drone_type"
	pgfamily "mavlink-device-management-service/internal/infrastructure/persistence/postgres/family"
	pggcscontroller "mavlink-device-management-service/internal/infrastructure/persistence/postgres/gcs_controller"
	pgidentifiercounter "mavlink-device-management-service/internal/infrastructure/persistence/postgres/identifier_counter"
	pgjob "mavlink-device-management-service/internal/infrastructure/persistence/postgres/job"
	pgjobexecution "mavlink-device-management-service/internal/infrastructure/persistence/postgres/job_execution"
	pgoutbox "mavlink-device-management-service/internal/infrastructure/persistence/postgres/outbox"
	pgpolicy "mavlink-device-management-service/internal/infrastructure/persistence/postgres/policy"
	pgpresence "mavlink-device-management-service/internal/infrastructure/persistence/postgres/presence"
	pgrefreshtoken "mavlink-device-management-service/internal/infrastructure/persistence/postgres/refresh_token"
	pgsoftwarepackage "mavlink-device-management-service/internal/infrastructure/persistence/postgres/software_package"
	pgsystemsettings "mavlink-device-management-service/internal/infrastructure/persistence/postgres/system_settings"
	pguser "mavlink-device-management-service/internal/infrastructure/persistence/postgres/user"
	pguserrole "mavlink-device-management-service/internal/infrastructure/persistence/postgres/user_role"
	"mavlink-device-management-service/internal/infrastructure/scheduling"
	"mavlink-device-management-service/internal/presentation/http/handler"
	"mavlink-device-management-service/internal/presentation/http/response"
	"mavlink-device-management-service/internal/presentation/http/router"
	"mavlink-device-management-service/internal/presentation/realtime"
	"mavlink-device-management-service/pkg/instanceid"
)

// Root holds the HTTP server and infrastructure closers.
type Root struct {
	Cfg        *config.Config
	Server     *http.Server
	InstanceID string

	redis            *redis.Client
	pg               *postgres.Pool
	kafka            *kafka.Client
	producer         *kafka.Producer
	relay            *outbox.Relay
	presenceConsumer *kafka.Consumer
	presenceSvc      *apppresence.Service
	staleRecovery    *apppresence.StaleRecovery
	socket           *realtime.Server

	schedulerCancel context.CancelFunc
	schedulerDone   chan struct{}
}

// Build connects Redis, PostgreSQL, then Kafka if enabled, then builds Gin.
func Build(cfg *config.Config) (*Root, error) {
	r := &Root{Cfg: cfg, InstanceID: instanceid.New()}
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
	if err := r.startScheduler(); err != nil {
		r.CloseInfra()
		return nil, err
	}
	resp := response.New()
	outboxRepo := pgoutbox.NewOutboxRepository(r.pg)
	policyRepo := pgpolicy.NewPolicyRepository(r.pg)
	settingsRepo := pgsystemsettings.NewSystemSettingsRepository(r.pg)
	settingsCipher, err := appcrypto.NewSettingsCipher(cfg.Secrets.SystemSettingsEncKey, cfg.Secrets.SystemSettingsEncKeyID)
	if err != nil {
		r.CloseInfra()
		return nil, r.fail("system settings cipher", err)
	}
	settingsSvc := appsystemsettings.NewService(settingsRepo, settingsCipher)
	certs := handler.NewCerts(appcert.NewIssuer(), resp)
	pkgRepo := pgsoftwarepackage.NewSoftwarePackageRepository(r.pg)
	pkgSvc, err := appsoftwarepackage.NewService(pkgRepo, r.pg, appsoftwarepackage.Policy{
		MaxUploadBytes: cfg.SoftwarePackages.MaxUploadBytes,
	})
	if err != nil {
		r.CloseInfra()
		return nil, r.fail("software packages", err)
	}
	softwarePackages := handler.NewSoftwarePackages(pkgSvc, resp, cfg.List)
	systemSettings := handler.NewSystemSettings(settingsSvc, resp)
	droneTypeRepo := pgdronetype.NewDroneTypeRepository(r.pg)
	droneTypes := handler.NewDroneTypes(appdronetype.NewService(droneTypeRepo), resp)
	roleListSvc, err := applistroles.NewService(pguserrole.NewUserRoleRepository(r.pg))
	if err != nil {
		r.CloseInfra()
		return nil, r.fail("list roles", err)
	}
	roles := handler.NewRoles(roleListSvc, resp)
	droneRepo := pgdrone.NewDroneRepository(r.pg)
	drones := handler.NewDrones(appdrone.NewService(droneRepo, droneTypeRepo), resp, cfg.List)
	identifierCounters := pgidentifiercounter.NewIdentifierCounterRepository(r.pg)
	clientIssuer := appcert.NewIssuer()
	dmLinkRepo := pgdmlink.NewDMLinkRepository(r.pg)
	dmLinks := handler.NewDMLinks(appdmlink.NewService(
		dmLinkRepo,
		identifierCounters,
		settingsSvc,
		clientIssuer,
		settingsCipher,
		r.pg,
	), resp, cfg.List)
	gcsControllerRepo := pggcscontroller.NewGCSControllerRepository(r.pg)
	gcsControllers := handler.NewGCSControllers(appgcscontroller.NewService(
		gcsControllerRepo,
		identifierCounters,
		settingsSvc,
		clientIssuer,
		settingsCipher,
		r.pg,
	), resp, cfg.List)
	connectionRepo := pgconnection.NewConnectionRepository(r.pg)
	policySvc := apppolicy.NewService(
		dmLinkRepo,
		gcsControllerRepo,
		connectionRepo,
		policyRepo,
		identifierCounters,
		outboxRepo,
		r.pg,
		cfg.Outbox,
	)
	policy := handler.NewPolicy(policySvc, resp, cfg.List)
	connectionSvc := appconnection.NewService(
		connectionRepo,
		pgconnectionpackage.NewConnectionPackageRepository(r.pg),
		pkgRepo,
		droneRepo,
		dmLinkRepo,
		gcsControllerRepo,
		settingsSvc,
		settingsCipher,
		redis.NewConnectionPackageDownloadCache(r.redis),
		appconnection.Policy{
			DownloadURLBase:  cfg.ConnectionPackages.DownloadURLBase,
			DownloadTokenTTL: cfg.ConnectionPackages.DownloadTokenTTL.Duration(),
			Agent: appconnection.AgentPaths{
				CAFile:                cfg.ConnectionPackages.Agent.CAFile,
				CertFile:              cfg.ConnectionPackages.Agent.CertFile,
				KeyFile:               cfg.ConnectionPackages.Agent.KeyFile,
				BinaryFilenamePattern: cfg.ConnectionPackages.Agent.BinaryFilenamePattern,
				Mode:                  cfg.DMLinks.PackageSerial.Mode,
				Device:                cfg.DMLinks.PackageSerial.Device,
				Baud:                  cfg.DMLinks.PackageSerial.Baud,
			},
			GCSConnector: appconnection.GCSConnectorPaths{
				DataDir:               cfg.ConnectionPackages.GCSConnector.DataDir,
				CAFile:                cfg.ConnectionPackages.GCSConnector.CAFile,
				CertFile:              cfg.ConnectionPackages.GCSConnector.CertFile,
				KeyFile:               cfg.ConnectionPackages.GCSConnector.KeyFile,
				BinaryFilenamePattern: cfg.ConnectionPackages.GCSConnector.BinaryFilenamePattern,
			},
			Video: appconnection.VideoEndpoints{
				Enabled:         cfg.ConnectionPackages.Video.Enabled,
				Host:            cfg.ConnectionPackages.Video.Host,
				SRTPort:         cfg.ConnectionPackages.Video.SRTPort,
				TokenPort:       cfg.ConnectionPackages.Video.TokenPort,
				WHEPPort:        cfg.ConnectionPackages.Video.WHEPPort,
				BitrateBPS:      cfg.ConnectionPackages.Video.BitrateBPS,
				AdaptiveBitrate: cfg.ConnectionPackages.Video.AdaptiveBitrate,
			},
		},
	)
	connectionSvc.SetPolicyPublisher(policySvc)
	connections := handler.NewConnections(connectionSvc, resp, cfg.List)
	auth, err := r.buildAuth(resp)
	if err != nil {
		r.CloseInfra()
		return nil, err
	}
	authHandler, usersHandler, codec, userPresence := auth.authHandler, auth.usersHandler, auth.codec, auth.presence
	if err := r.startRelay(outboxRepo, policyRepo); err != nil {
		r.CloseInfra()
		return nil, err
	}
	if err := r.startPresenceConsumer(); err != nil {
		r.CloseInfra()
		return nil, err
	}
	ginEngine := router.New(router.Handlers{
		Health:           handler.NewHealth(r.pg.Ping, resp),
		Certs:            certs,
		Policy:           policy,
		Auth:             authHandler,
		Users:            usersHandler,
		SoftwarePackages: softwarePackages,
		SystemSettings:   systemSettings,
		DroneTypes:       droneTypes,
		Roles:            roles,
		Drones:           drones,
		DMLinks:          dmLinks,
		GCSControllers:   gcsControllers,
		Connections:      connections,
	}, cfg.Server.RunMode, router.Access{
		Codec:      codec,
		CookieName: cfg.Auth.Cookie.AccessName,
	})

	httpHandler := http.Handler(ginEngine)
	if cfg.Socket.Enabled {
		redisOpts, err := realtime.RedisOptionsFromConfig(cfg)
		if err != nil {
			r.CloseInfra()
			return nil, r.fail("socket redis options", err)
		}
		sock, err := realtime.New(realtime.Options{
			Config:     cfg.Socket,
			RedisOpts:  redisOpts,
			Codec:      codec,
			CookieName: cfg.Auth.Cookie.AccessName,
			Presence:   userPresence,
		})
		if err != nil {
			r.CloseInfra()
			return nil, r.fail("socket", err)
		}
		r.socket = sock
		auth.logout.SetSessionTerminator(sock)
		auth.changePassword.SetUserTerminator(sock)
		r.wireDeviceConnectionBroadcaster(sock)
		mux := http.NewServeMux()
		mux.Handle(sock.Path()+"/", sock.Handler())
		mux.Handle("/", ginEngine)
		httpHandler = mux
		slog.Info("socket.io enabled", "path", sock.Path())
	}

	r.Server = &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.InternalPort),
		Handler: httpHandler,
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
	if topic := strings.TrimSpace(r.Cfg.Outbox.PolicyTopic); topic != "" {
		created, err := kafka.EnsureTopic(r.Cfg, topic)
		if err != nil {
			return r.fail("kafka", err)
		}
		slog.Info("kafka topic", "topic", topic, "created", created)
	}
	if topic := strings.TrimSpace(r.Cfg.Presence.Topic); topic != "" {
		created, err := kafka.EnsureTopic(r.Cfg, topic)
		if err != nil {
			return r.fail("kafka", err)
		}
		slog.Info("kafka topic", "topic", topic, "created", created)
	}
	return nil
}

type authStack struct {
	authHandler    *handler.Auth
	usersHandler   *handler.Users
	codec          appauth.TokenCodec
	presence       *appuserpresence.Service
	logout         *applogout.Service
	changePassword *appchangepassword.Service
}

func (r *Root) buildAuth(resp response.Responder) (authStack, error) {
	hasher, err := appcrypto.NewArgon2id(appcrypto.Params{
		MemoryKiB:   uint32(r.Cfg.Auth.Password.Argon2.MemoryKiB),
		Iterations:  uint32(r.Cfg.Auth.Password.Argon2.Iterations),
		Parallelism: uint8(r.Cfg.Auth.Password.Argon2.Parallelism),
		SaltLength:  uint32(r.Cfg.Auth.Password.Argon2.SaltLength),
		KeyLength:   uint32(r.Cfg.Auth.Password.Argon2.KeyLength),
		MaxPassword: r.Cfg.Auth.Password.MaxLength,
	})
	if err != nil {
		return authStack{}, r.fail("auth hasher", err)
	}
	signer, err := appjwt.NewSigner(
		r.Cfg.Secrets.JWTSigningKeyPEM,
		r.Cfg.Secrets.JWTKeyID,
		r.Cfg.Auth.JWT.Issuer,
		r.Cfg.Auth.JWT.Audience,
	)
	if err != nil {
		return authStack{}, r.fail("auth jwt", err)
	}
	users := pguser.NewUserRepository(r.pg)
	tokens := pgrefreshtoken.NewRefreshTokenRepository(r.pg)
	families := pgfamily.NewFamilyRepository(r.pg, tokens)
	svc, err := appauth.NewService(users, tokens, families, r.pg, hasher, signer, appauth.Policy{
		MaxPasswordLength: r.Cfg.Auth.Password.MaxLength,
		FailureThreshold:  r.Cfg.Auth.Lockout.FailureThreshold,
		LockDuration:      r.Cfg.Auth.Lockout.Duration.Duration(),
		AccessTTL:         r.Cfg.Auth.JWT.AccessTTL.Duration(),
		RefreshTTL:        r.Cfg.Auth.JWT.RefreshTTL.Duration(),
	})
	if err != nil {
		return authStack{}, r.fail("auth login", err)
	}
	successor, err := appcrypto.NewSuccessorCipher(r.Cfg.Secrets.JWTSuccessorKey, r.Cfg.Auth.Refresh.SuccessorKeyID)
	if err != nil {
		return authStack{}, r.fail("auth successor", err)
	}
	refreshSvc, err := apprefresh.NewService(
		signer, tokens, families, r.pg, redis.NewReplayCache(r.redis), successor,
		apprefresh.Policy{
			AccessTTL:   r.Cfg.Auth.JWT.AccessTTL.Duration(),
			RefreshTTL:  r.Cfg.Auth.JWT.RefreshTTL.Duration(),
			ReplayTTL:   r.Cfg.Auth.Refresh.ReplayCacheTTL.Duration(),
			GraceWindow: r.Cfg.Auth.Refresh.Grace.Duration(),
			Family: apprefresh.FamilyPolicy{
				Enabled:        strings.EqualFold(strings.TrimSpace(r.Cfg.Auth.Refresh.Policy), "family"),
				MaxAge:         r.Cfg.Auth.Refresh.FamilyMaxAge.Duration(),
				AbuseThreshold: r.Cfg.Auth.Refresh.AbuseThreshold,
			},
			SessionBinding: refreshtoken.SessionBindingMode(r.Cfg.Auth.Refresh.SessionBinding),
		},
	)
	if err != nil {
		return authStack{}, r.fail("auth refresh", err)
	}
	logoutSvc, err := applogout.NewService(families, users, r.pg)
	if err != nil {
		return authStack{}, r.fail("auth logout", err)
	}
	changeSvc, err := appchangepassword.NewService(users, families, r.pg, hasher, appchangepassword.Policy{
		MaxPasswordLength: r.Cfg.Auth.Password.MaxLength,
		FailureThreshold:  r.Cfg.Auth.Lockout.FailureThreshold,
		LockDuration:      r.Cfg.Auth.Lockout.Duration.Duration(),
	})
	if err != nil {
		return authStack{}, r.fail("auth change password", err)
	}
	setSvc, err := appsetpassword.NewService(users, families, r.pg, hasher, appsetpassword.Policy{
		MaxPasswordLength: r.Cfg.Auth.Password.MaxLength,
	})
	if err != nil {
		return authStack{}, r.fail("auth set password", err)
	}
	statusSvc, err := appuserstatus.NewService(users, families, r.pg)
	if err != nil {
		return authStack{}, r.fail("auth user status", err)
	}
	createSvc, err := appcreateuser.NewService(users, hasher, appcreateuser.Policy{
		MaxPasswordLength: r.Cfg.Auth.Password.MaxLength,
	})
	if err != nil {
		return authStack{}, r.fail("auth create user", err)
	}
	var userPresence *appuserpresence.Service
	if r.Cfg.Socket.Enabled {
		store := redis.NewUserPresenceStore(
			r.redis,
			r.Cfg.Socket.UserPresence.RedisKeyPrefix,
			r.Cfg.Socket.UserPresence.RedisTTL.Duration(),
			r.Cfg.Socket.UserPresence.ActivityTouchInterval.Duration(),
		)
		userPresence = appuserpresence.NewService(store, users)
	}
	listSvc, err := applistusers.NewService(users)
	if err != nil {
		return authStack{}, r.fail("auth list users", err)
	}
	return authStack{
		authHandler:    handler.NewAuth(svc, refreshSvc, logoutSvc, changeSvc, resp, r.Cfg.Auth.Cookie),
		usersHandler:   handler.NewUsers(createSvc, setSvc, statusSvc, listSvc, resp, r.Cfg.List),
		codec:          signer,
		presence:       userPresence,
		logout:         logoutSvc,
		changePassword: changeSvc,
	}, nil
}

func (r *Root) startRelay(repo port.OutboxRepository, pubs port.PolicyRepository) error {
	if !r.Cfg.Outbox.Enabled || !r.Cfg.Outbox.RelayEnabled {
		return nil
	}
	if r.kafka == nil {
		return fmt.Errorf("outbox relay requires kafka")
	}
	p, err := kafka.NewProducer(r.Cfg)
	if err != nil {
		return r.fail("kafka producer", err)
	}
	r.producer = p
	r.relay = outbox.NewRelay(r.pg, repo, pubs, p, r.Cfg.Outbox)
	r.relay.Start(context.Background())
	return nil
}

func (r *Root) wireDeviceConnectionBroadcaster(sock *realtime.Server) {
	if sock == nil {
		return
	}
	if r.presenceSvc != nil {
		r.presenceSvc.SetDeviceConnectionBroadcaster(sock)
	}
	if r.staleRecovery != nil {
		r.staleRecovery.SetDeviceConnectionBroadcaster(sock)
	}
}

func (r *Root) startPresenceConsumer() error {
	if !r.Cfg.Kafka.Enabled {
		return nil
	}
	if r.kafka == nil {
		return fmt.Errorf("presence consumer requires kafka")
	}
	topic := strings.TrimSpace(r.Cfg.Presence.Topic)
	groupID := strings.TrimSpace(r.Cfg.Presence.GroupID)
	svc := apppresence.NewService(
		pgpresence.NewPresenceEventInboxRepository(r.pg),
		pgpresence.NewPresenceConnectionRepository(r.pg),
		pgpresence.NewPresenceEndpointStatusRepository(r.pg),
		r.pg,
		pgdmlink.NewDMLinkRepository(r.pg),
		pggcscontroller.NewGCSControllerRepository(r.pg),
	)
	cons, err := r.kafka.Consume(topic, groupID, svc.HandleKafkaValue, nil)
	if err != nil {
		return r.fail("presence consumer", err)
	}
	r.presenceConsumer = cons
	r.presenceSvc = svc
	slog.Info("presence consumer started", "topic", topic, "group_id", groupID)
	return nil
}

func (r *Root) startScheduler() error {
	if !r.Cfg.Scheduler.Enabled {
		slog.Info("scheduler disabled")
		return nil
	}
	if r.pg == nil {
		return fmt.Errorf("scheduler requires postgres")
	}
	if r.redis == nil {
		return fmt.Errorf("scheduler requires redis")
	}

	registry := appscheduler.NewRegistry()
	if err := registry.Register(
		domjob.Target{Service: r.Cfg.Identity.ServiceName, Action: apprunner.LogAction},
		apprunner.NewLog(),
	); err != nil {
		return r.fail("scheduler registry", err)
	}
	staleRecovery := apppresence.NewStaleRecovery(
		r.pg,
		pgpresence.NewPresenceConnectionRepository(r.pg),
		pgpresence.NewPresenceEndpointStatusRepository(r.pg),
		redis.NewPresenceRouterLiveness(r.redis, r.Cfg.Presence.RedisKeys.RouterPrefix),
		pgdmlink.NewDMLinkRepository(r.pg),
		pggcscontroller.NewGCSControllerRepository(r.pg),
	)
	r.staleRecovery = staleRecovery
	if err := registry.Register(
		domjob.Target{Service: r.Cfg.Identity.ServiceName, Action: apprunner.PresenceStaleAction},
		apprunner.NewPresenceStale(staleRecovery),
	); err != nil {
		return r.fail("scheduler registry", err)
	}

	jobRepo := pgjob.NewRepository(r.pg)
	execRepo := pgjobexecution.NewRepository(r.pg)
	executor := appscheduler.NewExecutor(
		r.pg,
		execRepo,
		redis.NewJobLock(r.redis, r.Cfg.Scheduler.LockKeyPrefix),
		registry,
		r.InstanceID,
		r.Cfg.Scheduler.LockGrace.Duration(),
	)
	sched, err := appscheduler.New(
		r.pg,
		jobRepo,
		execRepo,
		scheduling.NewCronPlanner(),
		executor,
		appscheduler.Config{
			PollInterval:      r.Cfg.Scheduler.PollInterval.Duration(),
			BatchSize:         r.Cfg.Scheduler.BatchSize,
			MaxConcurrentJobs: r.Cfg.Scheduler.MaxConcurrentJobs,
		},
	)
	if err != nil {
		return r.fail("scheduler", err)
	}

	slog.Info("scheduler runners registered",
		"targets", registry.Targets(),
		"instance_id", r.InstanceID,
	)

	runCtx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	r.schedulerCancel = cancel
	r.schedulerDone = done
	go func() {
		defer close(done)
		if err := sched.Run(runCtx); err != nil {
			slog.Error("scheduler stopped with error", "err", err)
		}
	}()
	return nil
}

// CloseInfra stops the scheduler first, then socket, presence/relay, Kafka, Redis, and the pool.
func (r *Root) CloseInfra() {
	if r.schedulerCancel != nil {
		r.schedulerCancel()
		r.schedulerCancel = nil
		if r.schedulerDone != nil {
			<-r.schedulerDone
			r.schedulerDone = nil
		}
	}
	if r.socket != nil {
		_ = r.socket.Close()
		r.socket = nil
	}
	if r.presenceConsumer != nil {
		_ = r.presenceConsumer.Close()
		r.presenceConsumer = nil
	}
	if r.relay != nil {
		r.relay.Stop()
		r.relay = nil
	}
	if r.producer != nil {
		_ = r.producer.Close()
		r.producer = nil
	}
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
	for _, secret := range []string{
		r.Cfg.Secrets.PostgresPassword,
		r.Cfg.Secrets.RedisPassword,
		r.Cfg.Secrets.KafkaPassword,
		r.Cfg.Secrets.JWTSigningKeyPEM,
		r.Cfg.Secrets.JWTSuccessorKey,
		r.Cfg.Secrets.SuperadminPassword,
		r.Cfg.Secrets.SystemSettingsEncKey,
	} {
		if secret != "" {
			s = strings.ReplaceAll(s, secret, "***")
		}
	}
	return fmt.Errorf("%s: %s", kind, s)
}
