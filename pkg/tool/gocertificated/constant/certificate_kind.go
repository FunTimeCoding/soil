package constant

import "crypto/x509"

type CertificateKind string

const (
	KindRoot         CertificateKind = "root"
	KindIntermediate CertificateKind = "intermediate"
	KindServer       CertificateKind = "server"
	KindClient       CertificateKind = "client"
	KindCodeSigning  CertificateKind = "code-signing"
)

var AuthorityKind = map[CertificateKind]bool{
	KindRoot:         true,
	KindIntermediate: true,
}

var LeafUsage = map[CertificateKind]x509.ExtKeyUsage{
	KindServer:      x509.ExtKeyUsageServerAuth,
	KindClient:      x509.ExtKeyUsageClientAuth,
	KindCodeSigning: x509.ExtKeyUsageCodeSigning,
}
