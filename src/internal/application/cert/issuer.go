package cert

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"math/big"
	"net"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"mavlink-device-management-service/internal/domain"
)

const (
	RoleDevice        = "device"
	RoleGCS           = "gcs"
	RoleDMLink        = "dm_link"
	RoleGCSController = "gcs_controller"
	caCommonName      = "mavlink-ops-ca"
	maxIDRunes        = 64
	maxDNSRunes       = 253
)

var clientRoles = map[string]struct{}{
	RoleDevice:        {},
	RoleGCS:           {},
	RoleDMLink:        {},
	RoleGCSController: {},
}

// Issued is a freshly minted certificate and its matching private key.
type Issued struct {
	Certificate string
	PrivateKey  string
	Fingerprint string
	NotBefore   time.Time
	NotAfter    time.Time
}

// IssuedClient is a client certificate plus the requested id and role.
type IssuedClient struct {
	Issued
	ID   string
	Role string
}

// IssuedServer is a server certificate plus the requested DNS name.
type IssuedServer struct {
	Issued
	DNS string
}

// Issuer builds certificates in memory and returns them. It stores nothing.
type Issuer struct{}

// NewIssuer returns a stateless issuer.
func NewIssuer() *Issuer {
	return &Issuer{}
}

// IssueCA builds a one-year self-signed CA.
func (Issuer) IssueCA() (Issued, error) {
	return sign(&x509.Certificate{
		Subject:               pkix.Name{CommonName: caCommonName},
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		MaxPathLen:            1,
	}, nil, nil)
}

// IssueClient builds a client certificate signed by the supplied CA.
func (Issuer) IssueClient(caCertPEM, caKeyPEM, id, role string) (IssuedClient, error) {
	id = strings.TrimSpace(id)
	if err := validateID(id); err != nil {
		return IssuedClient{}, err
	}
	if _, ok := clientRoles[role]; !ok {
		return IssuedClient{}, domain.ErrInvalidCertRole
	}
	ca, caKey, err := parseCA(caCertPEM, caKeyPEM)
	if err != nil {
		return IssuedClient{}, err
	}
	issued, err := issueLeaf(ca, caKey, pkix.Name{CommonName: id}, nil, x509.ExtKeyUsageClientAuth)
	if err != nil {
		return IssuedClient{}, err
	}
	return IssuedClient{Issued: issued, ID: id, Role: role}, nil
}

// IssueServer builds a server certificate signed by the supplied CA.
func (Issuer) IssueServer(caCertPEM, caKeyPEM, dns string) (IssuedServer, error) {
	dns = strings.TrimSpace(dns)
	if err := validateDNS(dns); err != nil {
		return IssuedServer{}, err
	}
	ca, caKey, err := parseCA(caCertPEM, caKeyPEM)
	if err != nil {
		return IssuedServer{}, err
	}
	issued, err := issueLeaf(ca, caKey, pkix.Name{CommonName: dns}, []string{dns}, x509.ExtKeyUsageServerAuth)
	if err != nil {
		return IssuedServer{}, err
	}
	return IssuedServer{Issued: issued, DNS: dns}, nil
}

func issueLeaf(ca *x509.Certificate, caKey *ecdsa.PrivateKey, subject pkix.Name, dns []string, usage x509.ExtKeyUsage) (Issued, error) {
	return sign(&x509.Certificate{
		Subject:     subject,
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{usage},
		DNSNames:    dns,
	}, ca, caKey)
}

// sign mints a P-256 cert. A nil parent is self-signed with the new key.
func sign(tmpl, parent *x509.Certificate, signer *ecdsa.PrivateKey) (Issued, error) {
	key, err := newKey()
	if err != nil {
		return Issued{}, err
	}
	now := time.Now().UTC()
	serial, err := newSerial()
	if err != nil {
		return Issued{}, err
	}
	tmpl.SerialNumber = serial
	tmpl.NotBefore = now.Add(-time.Minute)
	tmpl.NotAfter = now.AddDate(1, 0, 0)
	if parent == nil {
		parent = tmpl
		signer = key
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, parent, &key.PublicKey, signer)
	if err != nil {
		return Issued{}, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return Issued{}, err
	}
	return encode(cert, key)
}

func encode(cert *x509.Certificate, key *ecdsa.PrivateKey) (Issued, error) {
	pkcs8, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return Issued{}, err
	}
	sum := sha256.Sum256(cert.Raw)
	return Issued{
		Certificate: string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw})),
		PrivateKey:  string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8})),
		Fingerprint: hex.EncodeToString(sum[:]),
		NotBefore:   cert.NotBefore.UTC(),
		NotAfter:    cert.NotAfter.UTC(),
	}, nil
}

func parseCA(certPEM, keyPEM string) (*x509.Certificate, *ecdsa.PrivateKey, error) {
	cert, err := parseCertPEM(certPEM)
	if err != nil {
		return nil, nil, err
	}
	if !cert.IsCA || !cert.BasicConstraintsValid {
		return nil, nil, domain.ErrInvalidCertMaterial
	}
	key, err := parseKeyPEM(keyPEM)
	if err != nil {
		return nil, nil, err
	}
	pub, ok := cert.PublicKey.(*ecdsa.PublicKey)
	if !ok || key.Curve != elliptic.P256() || !pub.Equal(&key.PublicKey) {
		return nil, nil, domain.ErrInvalidCertMaterial
	}
	return cert, key, nil
}

func parseCertPEM(raw string) (*x509.Certificate, error) {
	der, err := decodePEM(raw, "CERTIFICATE")
	if err != nil {
		return nil, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, domain.ErrInvalidCertMaterial
	}
	return cert, nil
}

func parseKeyPEM(raw string) (*ecdsa.PrivateKey, error) {
	der, err := decodePEM(raw, "PRIVATE KEY")
	if err != nil {
		return nil, err
	}
	parsed, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, domain.ErrInvalidCertMaterial
	}
	key, ok := parsed.(*ecdsa.PrivateKey)
	if !ok {
		return nil, domain.ErrInvalidCertMaterial
	}
	return key, nil
}

func decodePEM(raw, typ string) ([]byte, error) {
	block, _ := pem.Decode([]byte(raw))
	if block == nil || block.Type != typ {
		return nil, domain.ErrInvalidCertMaterial
	}
	return block.Bytes, nil
}

func validateID(id string) error {
	n := utf8.RuneCountInString(id)
	if n < 1 || n > maxIDRunes || strings.ContainsFunc(id, unicode.IsControl) {
		return domain.ErrInvalidCertID
	}
	return nil
}

func validateDNS(dns string) error {
	n := utf8.RuneCountInString(dns)
	if n < 1 || n > maxDNSRunes || net.ParseIP(dns) != nil {
		return domain.ErrInvalidCertDNS
	}
	return nil
}

func newKey() (*ecdsa.PrivateKey, error) {
	return ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
}

func newSerial() (*big.Int, error) {
	return rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
}
