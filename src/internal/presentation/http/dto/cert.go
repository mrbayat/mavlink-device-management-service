package dto

import appcert "mavlink-device-management-service/internal/application/cert"

// IssueCARequest is the optional CA body. Extra fields are rejected by binding.
type IssueCARequest struct{}

// IssueClientRequest is the client issuance body.
type IssueClientRequest struct {
	CACertificate string `json:"ca_certificate"`
	CAPrivateKey  string `json:"ca_private_key"`
	ID            string `json:"id"`
	Role          string `json:"role"`
}

// IssueServerRequest is the server issuance body.
type IssueServerRequest struct {
	CACertificate string `json:"ca_certificate"`
	CAPrivateKey  string `json:"ca_private_key"`
	DNS           string `json:"dns"`
}

// IssuedCertificateResponse is the shared issued-certificate body.
type IssuedCertificateResponse struct {
	Certificate string `json:"certificate"`
	PrivateKey  string `json:"private_key"`
	Fingerprint string `json:"fingerprint"`
	NotBefore   string `json:"not_before"`
	NotAfter    string `json:"not_after"`
}

// IssuedClientResponse is a client certificate plus id and role.
type IssuedClientResponse struct {
	IssuedCertificateResponse
	ID   string `json:"id"`
	Role string `json:"role"`
}

// IssuedServerResponse is a server certificate plus dns.
type IssuedServerResponse struct {
	IssuedCertificateResponse
	DNS string `json:"dns"`
}

// FromIssued maps a minted certificate to the HTTP body.
func FromIssued(issued appcert.Issued) IssuedCertificateResponse {
	return IssuedCertificateResponse{
		Certificate: issued.Certificate,
		PrivateKey:  issued.PrivateKey,
		Fingerprint: issued.Fingerprint,
		NotBefore:   rfc3339UTC(issued.NotBefore),
		NotAfter:    rfc3339UTC(issued.NotAfter),
	}
}

// FromIssuedClient maps a minted client certificate to the HTTP body.
func FromIssuedClient(issued appcert.IssuedClient) IssuedClientResponse {
	return IssuedClientResponse{
		IssuedCertificateResponse: FromIssued(issued.Issued),
		ID:                        issued.ID,
		Role:                      issued.Role,
	}
}

// FromIssuedServer maps a minted server certificate to the HTTP body.
func FromIssuedServer(issued appcert.IssuedServer) IssuedServerResponse {
	return IssuedServerResponse{
		IssuedCertificateResponse: FromIssued(issued.Issued),
		DNS:                       issued.DNS,
	}
}
