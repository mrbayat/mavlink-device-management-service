package connection

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/domain"
	domconnection "mavlink-device-management-service/internal/domain/connection"
	domdmlink "mavlink-device-management-service/internal/domain/dmlink"
	domdrone "mavlink-device-management-service/internal/domain/drone"
	domgcscontroller "mavlink-device-management-service/internal/domain/gcscontroller"
	dompolicy "mavlink-device-management-service/internal/domain/policy"
	"mavlink-device-management-service/internal/domain/port"
	domsoftwarepackage "mavlink-device-management-service/internal/domain/softwarepackage"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
)

// PolicyPublisher publishes the current router policy.
type PolicyPublisher interface {
	Publish(ctx context.Context, actor uuid.UUID) (dompolicy.Publication, error)
}

// ListInput is one page of connections plus optional endpoint and presence filters.
type ListInput struct {
	DMLinkID        uuid.UUID                    // uuid.Nil = no filter
	GCSControllerID uuid.UUID                    // uuid.Nil = no filter
	PresenceStatus  domconnection.PresenceStatus // empty = no presence filter
	Limit           int
	Page            int
}

// Policy is download-link settings and packaged agent/connector YAML layouts from YAML.
type Policy struct {
	DownloadURLBase  string
	DownloadTokenTTL time.Duration
	Agent            AgentPaths
	GCSConnector     GCSConnectorPaths
	Video            VideoEndpoints
}

// CASource loads decrypted system settings CA material.
type CASource interface {
	GetMaterial(ctx context.Context) (domsettings.Settings, error)
}

// MaterialCipher opens sealed DM Link and GCS Controller certificate PEM material.
type MaterialCipher interface {
	Decrypt(ciphertext []byte, keyID string, aad []byte) ([]byte, error)
}

// DownloadTokenCache stores a short-lived token → package id mapping in Redis.
type DownloadTokenCache interface {
	Save(ctx context.Context, token, packageID uuid.UUID, ttl time.Duration) error
	Get(ctx context.Context, token uuid.UUID) (packageID uuid.UUID, ok bool, err error)
}

// SoftwareBinarySource loads latest ACTIVE software package binaries for packaging
// (DMLINK/LINUX agent, GCS_CONNECTOR/WINDOWS connector).
type SoftwareBinarySource interface {
	GetLatestWithBinary(ctx context.Context, softwareType domsoftwarepackage.SoftwareType, osType domsoftwarepackage.OSType) (domsoftwarepackage.Package, error)
}

// Service runs connection use cases.
type Service struct {
	repo           port.ConnectionRepository
	packages       port.ConnectionPackageRepository
	softwarePkgs   SoftwareBinarySource
	drones         port.DroneRepository
	dmLinks        port.DMLinkRepository
	gcsControllers port.GCSControllerRepository
	settings       CASource
	cipher         MaterialCipher
	tokens         DownloadTokenCache
	policy         Policy
	publisher      PolicyPublisher
}

// NewService wires the repositories and certificate dependencies supplied by composition.
func NewService(
	repo port.ConnectionRepository,
	packages port.ConnectionPackageRepository,
	softwarePkgs SoftwareBinarySource,
	drones port.DroneRepository,
	dmLinks port.DMLinkRepository,
	gcsControllers port.GCSControllerRepository,
	settings CASource,
	cipher MaterialCipher,
	tokens DownloadTokenCache,
	policy Policy,
) *Service {
	return &Service{
		repo:           repo,
		packages:       packages,
		softwarePkgs:   softwarePkgs,
		drones:         drones,
		dmLinks:        dmLinks,
		gcsControllers: gcsControllers,
		settings:       settings,
		cipher:         cipher,
		tokens:         tokens,
		policy:         policy,
	}
}

// SetPolicyPublisher attaches optional router-policy Publish after connection create.
func (s *Service) SetPolicyPublisher(p PolicyPublisher) {
	if s != nil {
		s.publisher = p
	}
}

// Create stores an active connection after validating endpoint refs are present and ACTIVE.
// When publishPolicy is true, it also publishes the current router policy.
func (s *Service) Create(
	ctx context.Context,
	actor uuid.UUID,
	description, droneIDRaw, dmLinkIDRaw, gcsControllerIDRaw string,
	publishPolicy bool,
) (domconnection.Connection, error) {
	droneID, err := parseUUID(droneIDRaw)
	if err != nil {
		return domconnection.Connection{}, err
	}
	dmLinkID, err := parseUUID(dmLinkIDRaw)
	if err != nil {
		return domconnection.Connection{}, err
	}
	gcsControllerID, err := parseUUID(gcsControllerIDRaw)
	if err != nil {
		return domconnection.Connection{}, err
	}
	if err := s.requireActiveEndpoints(ctx, droneID, dmLinkID, gcsControllerID); err != nil {
		return domconnection.Connection{}, err
	}
	got, err := domconnection.New(uuid.Nil, description, droneID, dmLinkID, gcsControllerID, actor)
	if err != nil {
		return domconnection.Connection{}, err
	}
	if err := s.repo.Create(ctx, got); err != nil {
		return domconnection.Connection{}, err
	}
	if publishPolicy {
		if err := s.publishRouterPolicy(ctx, actor); err != nil {
			return domconnection.Connection{}, err
		}
	}
	return got, nil
}

func (s *Service) publishRouterPolicy(ctx context.Context, actor uuid.UUID) error {
	if s.publisher == nil {
		return errors.New("policy publisher is not configured")
	}
	if _, err := s.publisher.Publish(ctx, actor); err != nil {
		return fmt.Errorf("publish policy: %w", err)
	}
	return nil
}

// List returns one page of connections with endpoint display fields and presence.
func (s *Service) List(ctx context.Context, in ListInput) ([]domconnection.ListItem, int, error) {
	return s.repo.List(ctx, domconnection.ListFilter{
		DMLinkID:        in.DMLinkID,
		GCSControllerID: in.GCSControllerID,
		PresenceStatus:  in.PresenceStatus,
		Limit:           in.Limit,
		Offset:          (in.Page - 1) * in.Limit,
	})
}

// Get returns one connection by id without joining endpoint rows, or ErrConnectionNotFound.
func (s *Service) Get(ctx context.Context, id uuid.UUID) (domconnection.Connection, error) {
	return s.repo.Get(ctx, id)
}

// CreatePackage builds a zip of DM Link and GCS Controller certs, stores it unused,
// then returns a short-lived download URL whose token maps to the package id in Redis.
func (s *Service) CreatePackage(ctx context.Context, actor, connectionID uuid.UUID) (string, error) {
	conn, err := s.repo.Get(ctx, connectionID)
	if err != nil {
		return "", err
	}
	if conn.Status != domconnection.StatusActive {
		return "", domain.ErrInvalidConnection
	}
	settings, err := s.settings.GetMaterial(ctx)
	if err != nil {
		return "", err
	}
	drone, err := s.drones.Get(ctx, conn.DroneID)
	if err != nil {
		return "", err
	}
	dmLink, err := s.openActiveDMLinkMaterial(ctx, conn.DMLinkID)
	if err != nil {
		return "", err
	}
	gcs, err := s.openActiveGCSControllerMaterial(ctx, conn.GCSControllerID)
	if err != nil {
		return "", err
	}
	name, err := domconnection.BuildPackageName(
		drone.DisplayName,
		dmLink.DisplayName, dmLink.IdentifierID,
		gcs.DisplayName, gcs.IdentifierID,
	)
	if err != nil {
		return "", err
	}
	agentYAML, err := buildAgentYAML(s.policy.Agent, settings.RouterAddress, settings.RouterPort, dmLink)
	if err != nil {
		return "", domain.ErrInvalidConnectionPackage
	}
	connectorYAML, err := buildGCSConnectorYAML(
		s.policy.GCSConnector,
		settings.RouterAddress, settings.RouterPort,
		dmLink.ID, dmLink.IdentifierID,
		gcs,
	)
	if err != nil {
		return "", domain.ErrInvalidConnectionPackage
	}
	var agentVideoYAML, connectorVideoYAML string
	if s.policy.Video.Enabled {
		agentVideoYAML, err = buildAgentVideoYAML(s.policy.Video, settings.RouterAddress, s.policy.Agent, dmLink.ID)
		if err != nil {
			return "", domain.ErrInvalidConnectionPackage
		}
		connectorVideoYAML, err = buildGCSConnectorVideoYAML(
			s.policy.Video, settings.RouterAddress, s.policy.GCSConnector, dmLink.ID, gcs.IdentifierID,
		)
		if err != nil {
			return "", domain.ErrInvalidConnectionPackage
		}
	}
	zipBytes, err := buildConnectionPackageZip(packageContents{
		dmLink:             certBundle{caPEM: settings.CA.Certificate, clientPEM: dmLink.Certificate, clientKey: dmLink.PrivateKey},
		gcsController:      certBundle{caPEM: settings.CA.Certificate, clientPEM: gcs.Certificate, clientKey: gcs.PrivateKey},
		agentYAML:          agentYAML,
		gcsConnectorYAML:   connectorYAML,
		agentVideoYAML:     agentVideoYAML,
		gcsVideoYAML:       connectorVideoYAML,
		agentBinary:        s.optionalAgentBinary(ctx),
		gcsConnectorBinary: s.optionalGCSConnectorBinary(ctx),
	})
	if err != nil {
		return "", domain.ErrInvalidConnectionPackage
	}
	pkg, err := domconnection.NewPackage(conn.ID, name, zipBytes, actor, s.policy.DownloadTokenTTL)
	if err != nil {
		return "", err
	}
	if err := s.packages.Create(ctx, pkg); err != nil {
		return "", err
	}
	token, err := uuid.NewV7()
	if err != nil {
		return "", err
	}
	if err := s.tokens.Save(ctx, token, pkg.ID, s.policy.DownloadTokenTTL); err != nil {
		return "", err
	}
	return downloadURL(s.policy.DownloadURLBase, token), nil
}

// DownloadPackage resolves a one-time download token and returns the zip bytes after marking used.
func (s *Service) DownloadPackage(ctx context.Context, token uuid.UUID) (domconnection.Package, error) {
	packageID, ok, err := s.tokens.Get(ctx, token)
	if err != nil {
		return domconnection.Package{}, err
	}
	if !ok {
		return domconnection.Package{}, domain.ErrConnectionPackageNotFound
	}
	pkg, err := s.packages.GetWithBinary(ctx, packageID)
	if err != nil {
		return domconnection.Package{}, err
	}
	if err := pkg.MarkUsed(); err != nil {
		return domconnection.Package{}, err
	}
	if err := s.packages.MarkUsed(ctx, pkg); err != nil {
		return domconnection.Package{}, err
	}
	return pkg, nil
}

func downloadURL(base string, token uuid.UUID) string {
	return strings.TrimRight(strings.TrimSpace(base), "/") + "/" + token.String()
}

// optionalAgentBinary loads latest ACTIVE DMLINK/LINUX binary; incomplete payloads are omitted from the zip.
func (s *Service) optionalAgentBinary(ctx context.Context) packageBinaryFile {
	return s.optionalPackageBinary(ctx, domsoftwarepackage.SoftwareTypeDMLink, domsoftwarepackage.OSTypeLinux, s.policy.Agent.BinaryFilenamePattern)
}

// optionalGCSConnectorBinary loads latest ACTIVE GCS_CONNECTOR/WINDOWS binary; incomplete payloads are omitted from the zip.
func (s *Service) optionalGCSConnectorBinary(ctx context.Context) packageBinaryFile {
	return s.optionalPackageBinary(ctx, domsoftwarepackage.SoftwareTypeGCSConnector, domsoftwarepackage.OSTypeWindows, s.policy.GCSConnector.BinaryFilenamePattern)
}

func (s *Service) optionalPackageBinary(
	ctx context.Context,
	softwareType domsoftwarepackage.SoftwareType,
	osType domsoftwarepackage.OSType,
	filenamePattern string,
) packageBinaryFile {
	if s.softwarePkgs == nil {
		return packageBinaryFile{}
	}
	pkg, err := s.softwarePkgs.GetLatestWithBinary(ctx, softwareType, osType)
	if err != nil {
		return packageBinaryFile{}
	}
	name := packageBinaryFilename(filenamePattern, pkg.Version, string(pkg.FileFormat))
	if name == "" || strings.Contains(name, "{version}") {
		return packageBinaryFile{}
	}
	return packageBinaryFile{
		filename: name,
		data:     pkg.BinaryData,
		checksum: strings.TrimSpace(pkg.Checksum),
	}
}

// Deactivate marks an existing connection inactive and stores the result.
func (s *Service) Deactivate(ctx context.Context, actor, id uuid.UUID) (domconnection.Connection, error) {
	return s.apply(ctx, id, func(got *domconnection.Connection) error {
		return got.Deactivate(actor)
	})
}

// Activate marks an existing connection active and stores the result.
func (s *Service) Activate(ctx context.Context, actor, id uuid.UUID) (domconnection.Connection, error) {
	return s.apply(ctx, id, func(got *domconnection.Connection) error {
		return got.Activate(actor)
	})
}

func (s *Service) apply(ctx context.Context, id uuid.UUID, fn func(*domconnection.Connection) error) (domconnection.Connection, error) {
	got, err := s.repo.Get(ctx, id)
	if err != nil {
		return domconnection.Connection{}, err
	}
	if err := fn(&got); err != nil {
		return domconnection.Connection{}, err
	}
	if err := s.repo.Update(ctx, got); err != nil {
		return domconnection.Connection{}, err
	}
	return got, nil
}

func (s *Service) openActiveDMLinkMaterial(ctx context.Context, id uuid.UUID) (domdmlink.Link, error) {
	got, materialEnc, encKeyID, err := s.dmLinks.GetMaterial(ctx, id)
	if err != nil {
		return domdmlink.Link{}, err
	}
	if got.Status != domdmlink.StatusActive {
		return domdmlink.Link{}, domain.ErrInvalidConnection
	}
	plain, err := s.decryptMaterial(materialEnc, encKeyID, appcrypto.DMLinkMaterialAAD)
	if err != nil {
		return domdmlink.Link{}, err
	}
	cert, key, err := domdmlink.MaterialFromSealJSON(plain)
	if err != nil {
		return domdmlink.Link{}, err
	}
	got.Certificate = cert
	got.PrivateKey = key
	return got, nil
}

func (s *Service) openActiveGCSControllerMaterial(ctx context.Context, id uuid.UUID) (domgcscontroller.Controller, error) {
	got, materialEnc, encKeyID, err := s.gcsControllers.GetMaterial(ctx, id)
	if err != nil {
		return domgcscontroller.Controller{}, err
	}
	if got.Status != domgcscontroller.StatusActive {
		return domgcscontroller.Controller{}, domain.ErrInvalidConnection
	}
	plain, err := s.decryptMaterial(materialEnc, encKeyID, appcrypto.GCSControllerMaterialAAD)
	if err != nil {
		return domgcscontroller.Controller{}, err
	}
	cert, key, err := domgcscontroller.MaterialFromSealJSON(plain)
	if err != nil {
		return domgcscontroller.Controller{}, err
	}
	got.Certificate = cert
	got.PrivateKey = key
	return got, nil
}

func (s *Service) decryptMaterial(materialEnc []byte, encKeyID string, aad []byte) ([]byte, error) {
	plain, err := s.cipher.Decrypt(materialEnc, encKeyID, aad)
	if err != nil {
		if errors.Is(err, appcrypto.ErrSettingsUnavailable) {
			return nil, domain.ErrSystemSettingsUnavailable
		}
		return nil, err
	}
	return plain, nil
}

func (s *Service) requireActiveEndpoints(ctx context.Context, droneID, dmLinkID, gcsControllerID uuid.UUID) error {
	if err := s.requireActiveDrone(ctx, droneID); err != nil {
		return err
	}
	if err := s.requireActiveDMLink(ctx, dmLinkID); err != nil {
		return err
	}
	return s.requireActiveGCSController(ctx, gcsControllerID)
}

func (s *Service) requireActiveDrone(ctx context.Context, id uuid.UUID) error {
	got, err := s.drones.Get(ctx, id)
	if err != nil {
		return err
	}
	if got.Status != domdrone.StatusActive {
		return domain.ErrInvalidConnection
	}
	return nil
}

func (s *Service) requireActiveDMLink(ctx context.Context, id uuid.UUID) error {
	got, err := s.dmLinks.Get(ctx, id)
	if err != nil {
		return err
	}
	if got.Status != domdmlink.StatusActive {
		return domain.ErrInvalidConnection
	}
	return nil
}

func (s *Service) requireActiveGCSController(ctx context.Context, id uuid.UUID) error {
	got, err := s.gcsControllers.Get(ctx, id)
	if err != nil {
		return err
	}
	if got.Status != domgcscontroller.StatusActive {
		return domain.ErrInvalidConnection
	}
	return nil
}

func parseUUID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(strings.TrimSpace(raw))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, domain.ErrInvalidConnection
	}
	return id, nil
}
