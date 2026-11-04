package systemsettings

import (
	"context"
	"errors"

	"mavlink-device-management-service/internal/domain"
	"mavlink-device-management-service/internal/domain/port"
	domsettings "mavlink-device-management-service/internal/domain/systemsettings"
	appcrypto "mavlink-device-management-service/internal/infrastructure/crypto"
)

// SettingsCipher opens sealed system settings blobs.
type SettingsCipher interface {
	Decrypt(ciphertext []byte, keyID string, aad []byte) ([]byte, error)
}

// Service runs system settings use cases.
type Service struct {
	repo   port.SystemSettingsRepository
	cipher SettingsCipher
}

// NewService wires the repository and cipher supplied by composition.
func NewService(repo port.SystemSettingsRepository, cipher SettingsCipher) *Service {
	return &Service{repo: repo, cipher: cipher}
}

// Get returns the non-secret singleton settings view, including CA and server metadata.
func (s *Service) Get(ctx context.Context) (domsettings.PublicView, error) {
	rec, ca, server, err := s.open(ctx)
	if err != nil {
		return domsettings.PublicView{}, err
	}
	return domsettings.NewPublicView(rec, ca, server), nil
}

// GetMaterial returns the fully decrypted CA and server configs (including PEM).
func (s *Service) GetMaterial(ctx context.Context) (domsettings.Settings, error) {
	rec, ca, server, err := s.open(ctx)
	if err != nil {
		return domsettings.Settings{}, err
	}
	return domsettings.Settings{
		CA:                     ca,
		Server:                 server,
		RouterAddress:          rec.RouterAddress,
		AgentCertConfig:        rec.AgentCertConfig,
		GCSConnectorCertConfig: rec.GCSConnectorCertConfig,
		CreatedAt:              rec.CreatedAt,
		UpdatedAt:              rec.UpdatedAt,
	}, nil
}

func (s *Service) open(ctx context.Context) (domsettings.Record, domsettings.CAConfig, domsettings.ServerConfig, error) {
	rec, err := s.repo.Get(ctx)
	if err != nil {
		return domsettings.Record{}, domsettings.CAConfig{}, domsettings.ServerConfig{}, err
	}
	caPlain, err := s.decrypt(rec.CAConfigEnc, rec.EncKeyID, appcrypto.SettingsCAAD)
	if err != nil {
		return domsettings.Record{}, domsettings.CAConfig{}, domsettings.ServerConfig{}, err
	}
	serverPlain, err := s.decrypt(rec.ServerConfigEnc, rec.EncKeyID, appcrypto.SettingsServerAAD)
	if err != nil {
		return domsettings.Record{}, domsettings.CAConfig{}, domsettings.ServerConfig{}, err
	}
	ca, err := domsettings.CAConfigFromSealJSON(caPlain)
	if err != nil {
		return domsettings.Record{}, domsettings.CAConfig{}, domsettings.ServerConfig{}, domain.ErrSystemSettingsUnavailable
	}
	server, err := domsettings.ServerConfigFromSealJSON(serverPlain)
	if err != nil {
		return domsettings.Record{}, domsettings.CAConfig{}, domsettings.ServerConfig{}, domain.ErrSystemSettingsUnavailable
	}
	return rec, ca, server, nil
}

func (s *Service) decrypt(ciphertext []byte, keyID string, aad []byte) ([]byte, error) {
	plain, err := s.cipher.Decrypt(ciphertext, keyID, aad)
	if err != nil {
		if errors.Is(err, appcrypto.ErrSettingsUnavailable) {
			return nil, domain.ErrSystemSettingsUnavailable
		}
		return nil, err
	}
	return plain, nil
}
