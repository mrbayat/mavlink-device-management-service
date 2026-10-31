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
	rec, err := s.repo.Get(ctx)
	if err != nil {
		return domsettings.PublicView{}, err
	}
	caPlain, err := s.decrypt(rec.CAConfigEnc, rec.EncKeyID, appcrypto.SettingsCAAD)
	if err != nil {
		return domsettings.PublicView{}, err
	}
	serverPlain, err := s.decrypt(rec.ServerConfigEnc, rec.EncKeyID, appcrypto.SettingsServerAAD)
	if err != nil {
		return domsettings.PublicView{}, err
	}
	ca, err := domsettings.CAConfigFromSealJSON(caPlain)
	if err != nil {
		return domsettings.PublicView{}, domain.ErrSystemSettingsUnavailable
	}
	server, err := domsettings.ServerConfigFromSealJSON(serverPlain)
	if err != nil {
		return domsettings.PublicView{}, domain.ErrSystemSettingsUnavailable
	}
	return domsettings.NewPublicView(rec, ca, server), nil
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
