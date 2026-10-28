package jwt

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/application/auth"
	"mavlink-device-management-service/internal/domain/user"
)

const algorithm = "ES256"

var (
	errInvalidToken = errors.New("invalid token")
	errNotES256     = errors.New("not an ES256 private key")
)

// Signer issues and checks management ES256 tokens. The algorithm is fixed; a
// token whose header names any other alg is rejected before the signature is used.
type Signer struct {
	key      *ecdsa.PrivateKey
	kid      string
	issuer   string
	audience string
}

var _ auth.TokenSigner = (*Signer)(nil)
var _ auth.TokenCodec = (*Signer)(nil)

// NewSigner parses a PEM private key. Literal \n sequences are turned into newlines.
func NewSigner(pemText, kid, issuer, audience string) (*Signer, error) {
	key, err := parseES256PrivateKey(pemText)
	if err != nil {
		return nil, err
	}
	if kid == "" || issuer == "" || audience == "" {
		return nil, errors.New("jwt kid, issuer, and audience are required")
	}
	return &Signer{key: key, kid: kid, issuer: issuer, audience: audience}, nil
}

// Sign writes a compact JWT. It does not log the token.
func (s *Signer) Sign(claims auth.TokenClaims) (string, error) {
	if claims.Use != auth.TokenUseAccess && claims.Use != auth.TokenUseRefresh {
		return "", fmt.Errorf("token use %q is not allowed", claims.Use)
	}
	if claims.Role != user.RoleSuperadmin && claims.Role != user.RoleAdmin {
		return "", errors.New("token role must be SUPERADMIN or ADMIN")
	}
	if claims.Subject == uuid.Nil || claims.SessionID == uuid.Nil || claims.JTI == uuid.Nil {
		return "", errors.New("token subject, session, and jti are required")
	}
	if !claims.ExpiresAt.After(claims.IssuedAt) {
		return "", errors.New("token expiry must be after issuance")
	}

	header, err := encodeSegment(tokenHeader{Alg: algorithm, Typ: "JWT", KID: s.kid})
	if err != nil {
		return "", err
	}
	body, err := encodeSegment(tokenBody{
		Issuer:    s.issuer,
		Audience:  s.audience,
		Subject:   claims.Subject.String(),
		Role:      string(claims.Role),
		SessionID: claims.SessionID.String(),
		JTI:       claims.JTI.String(),
		IssuedAt:  claims.IssuedAt.Unix(),
		ExpiresAt: claims.ExpiresAt.Unix(),
		TokenUse:  claims.Use,
	})
	if err != nil {
		return "", err
	}
	signingInput := header + "." + body
	sum := sha256.Sum256([]byte(signingInput))
	r, sigS, err := ecdsa.Sign(rand.Reader, s.key, sum[:])
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	raw := make([]byte, 64)
	r.FillBytes(raw[:32])
	sigS.FillBytes(raw[32:])
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(raw), nil
}

// Parse verifies the signature and the issuer, audience, expiry, role, and use.
// now at the expiry second is already expired.
func (s *Signer) Parse(compact string, now time.Time) (auth.TokenClaims, error) {
	parts := strings.Split(compact, ".")
	if len(parts) != 3 {
		return auth.TokenClaims{}, errInvalidToken
	}
	var header tokenHeader
	if err := decodeSegment(parts[0], &header); err != nil {
		return auth.TokenClaims{}, errInvalidToken
	}
	if header.Alg != algorithm || header.Typ != "JWT" || header.KID != s.kid {
		return auth.TokenClaims{}, errInvalidToken
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(raw) != 64 {
		return auth.TokenClaims{}, errInvalidToken
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	r := new(big.Int).SetBytes(raw[:32])
	sigS := new(big.Int).SetBytes(raw[32:])
	if !ecdsa.Verify(&s.key.PublicKey, sum[:], r, sigS) {
		return auth.TokenClaims{}, errInvalidToken
	}

	var body tokenBody
	if err := decodeSegment(parts[1], &body); err != nil {
		return auth.TokenClaims{}, errInvalidToken
	}
	if body.Issuer != s.issuer || body.Audience != s.audience {
		return auth.TokenClaims{}, errInvalidToken
	}
	if body.Role != string(user.RoleSuperadmin) && body.Role != string(user.RoleAdmin) {
		return auth.TokenClaims{}, errInvalidToken
	}
	if body.TokenUse != auth.TokenUseAccess && body.TokenUse != auth.TokenUseRefresh {
		return auth.TokenClaims{}, errInvalidToken
	}
	subject, err := requiredUUID(body.Subject)
	if err != nil {
		return auth.TokenClaims{}, err
	}
	sessionID, err := requiredUUID(body.SessionID)
	if err != nil {
		return auth.TokenClaims{}, err
	}
	jti, err := requiredUUID(body.JTI)
	if err != nil {
		return auth.TokenClaims{}, err
	}
	expiresAt := time.Unix(body.ExpiresAt, 0).UTC()
	if !now.UTC().Before(expiresAt) {
		return auth.TokenClaims{}, errInvalidToken
	}
	return auth.TokenClaims{
		Use:       body.TokenUse,
		Subject:   subject,
		Role:      user.Role(body.Role),
		SessionID: sessionID,
		JTI:       jti,
		IssuedAt:  time.Unix(body.IssuedAt, 0).UTC(),
		ExpiresAt: expiresAt,
	}, nil
}

// ParseRefresh is Parse plus a required use=refresh.
func (s *Signer) ParseRefresh(compact string, now time.Time) (auth.TokenClaims, error) {
	return s.parseUse(compact, now, auth.TokenUseRefresh)
}

// ParseAccess is Parse plus a required use=access.
func (s *Signer) ParseAccess(compact string, now time.Time) (auth.TokenClaims, error) {
	return s.parseUse(compact, now, auth.TokenUseAccess)
}

func (s *Signer) parseUse(compact string, now time.Time, use string) (auth.TokenClaims, error) {
	claims, err := s.Parse(compact, now)
	if err != nil || claims.Use != use {
		return auth.TokenClaims{}, errInvalidToken
	}
	return claims, nil
}

type tokenHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
	KID string `json:"kid"`
}

type tokenBody struct {
	Issuer    string `json:"iss"`
	Audience  string `json:"aud"`
	Subject   string `json:"sub"`
	Role      string `json:"role"`
	SessionID string `json:"sid"`
	JTI       string `json:"jti"`
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
	TokenUse  string `json:"token_use"`
}

func requiredUUID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil {
		return uuid.UUID{}, errInvalidToken
	}
	return id, nil
}

func encodeSegment(v any) (string, error) {
	body, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("encode token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(body), nil
}

func decodeSegment(segment string, dest any) error {
	body, err := base64.RawURLEncoding.DecodeString(segment)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, dest)
}

func parseES256PrivateKey(pemText string) (*ecdsa.PrivateKey, error) {
	normalized := strings.TrimSpace(pemText)
	normalized = strings.ReplaceAll(normalized, `\r\n`, "\n")
	normalized = strings.ReplaceAll(normalized, `\n`, "\n")
	block, _ := pem.Decode([]byte(normalized))
	if block == nil {
		return nil, errNotES256
	}
	var parsed any
	var err error
	switch block.Type {
	case "PRIVATE KEY":
		parsed, err = x509.ParsePKCS8PrivateKey(block.Bytes)
	case "EC PRIVATE KEY":
		parsed, err = x509.ParseECPrivateKey(block.Bytes)
	default:
		return nil, errNotES256
	}
	if err != nil {
		return nil, errNotES256
	}
	key, ok := parsed.(*ecdsa.PrivateKey)
	if !ok || key.Curve != elliptic.P256() {
		return nil, errNotES256
	}
	return key, nil
}
