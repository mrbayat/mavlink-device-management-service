package jwt

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/application/auth"
	"mavlink-device-management-service/internal/domain/user"
)

func TestSignerRoundTrip(t *testing.T) {
	signer := testSigner(t, "mavlink-management")
	now := time.Unix(1_700_000_000, 0).UTC()
	sub := uuid.MustParse("01900000-0000-7000-8000-000000000002")
	sid := uuid.MustParse("0193b000-0000-7000-8000-000000000010")
	jti := uuid.MustParse("0193b000-0000-7000-8000-000000000011")
	compact, err := signer.Sign(auth.TokenClaims{
		Use:       auth.TokenUseAccess,
		Subject:   sub,
		Role:      user.RoleSuperadmin,
		SessionID: sid,
		JTI:       jti,
		IssuedAt:  now,
		ExpiresAt: now.Add(15 * time.Minute),
	})
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	got, err := signer.Parse(compact, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got.Use != auth.TokenUseAccess || got.Role != user.RoleSuperadmin || got.Subject != sub ||
		got.SessionID != sid || got.JTI != jti {
		t.Fatalf("claims = %+v", got)
	}
	if _, err := signer.Parse(compact, now.Add(15*time.Minute)); err == nil {
		t.Fatal("token was accepted at expiry")
	}
	if _, err := signer.ParseRefresh(compact, now.Add(time.Minute)); err == nil {
		t.Fatal("access token accepted as refresh")
	}
	gotAccess, err := signer.ParseAccess(compact, now.Add(time.Minute))
	if err != nil || gotAccess.Use != auth.TokenUseAccess {
		t.Fatalf("ParseAccess: %+v %v", gotAccess, err)
	}
}

func TestSignerRejectsOtherAlgorithm(t *testing.T) {
	signer := testSigner(t, "mavlink-management")
	now := time.Unix(1_700_000_000, 0).UTC()
	compact, err := signer.Sign(auth.TokenClaims{
		Use:       auth.TokenUseRefresh,
		Subject:   uuid.MustParse("01900000-0000-7000-8000-000000000002"),
		Role:      user.RoleAdmin,
		SessionID: uuid.MustParse("0193b000-0000-7000-8000-000000000010"),
		JTI:       uuid.MustParse("0193b000-0000-7000-8000-000000000011"),
		IssuedAt:  now,
		ExpiresAt: now.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	parts := strings.Split(compact, ".")
	none, err := encodeSegment(tokenHeader{Alg: "none", Typ: "JWT", KID: "local-es256-1"})
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if _, err := signer.Parse(none+"."+parts[1]+".", now); err == nil {
		t.Fatal("accepted alg none")
	}
	tampered := parts[0] + "." + parts[1] + "." + base64.RawURLEncoding.EncodeToString(make([]byte, 64))
	if _, err := signer.Parse(tampered, now); err == nil {
		t.Fatal("accepted a forged signature")
	}
}

func testSigner(t *testing.T, audience string) *Signer {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal key: %v", err)
	}
	encoded := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	signer, err := NewSigner(strings.ReplaceAll(string(encoded), "\n", `\n`), "local-es256-1", "mavlink-device-management-service", audience)
	if err != nil {
		t.Fatalf("NewSigner: %v", err)
	}
	return signer
}
