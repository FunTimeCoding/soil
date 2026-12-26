package constant

import (
	"github.com/funtimecoding/soil/pkg/identity"
	"time"
)

var Identity = identity.New(
	"gocertificated",
	"Internal certificate authority",
	"gocertificated",
).WithInstructions(
	"Internal certificate authority - root and constrained intermediates, certificate signing requests, revocation.",
)

const (
	RootValidityYear         = 20
	IntermediateValidityYear = 10
	LeafValidityDay          = 90
	RevocationListDay        = 7
	ExpiryHorizonDay         = 30
	ClockSkew                = time.Hour
)

const (
	SerialBit  = 128
	SerialBase = 16
)

const (
	LiveState    = "live"
	ExpiredState = "expired"
	RevokedState = "revoked"
)

const ForgePeer = "gitlab forge"
const (
	RootAuthority  = "root"
	PublishBranch  = "main"
	PublishMessage = "publish"
)

const AnyName = ""
const (
	CertificateBlock    = "CERTIFICATE"
	KeyBlock            = "PRIVATE KEY"
	RevocationListBlock = "X509 CRL"
	SigningRequestBlock = "CERTIFICATE REQUEST"
)

const (
	CertificateFile = "certificate.pem"
	KeyFile         = "key.pem"
)

const (
	SecretCertificateKey = "tls.crt"
	SecretKeyKey         = "tls.key"
	SecretType           = "kubernetes.io/tls"
	SecretExtension      = ".yaml"
)

const (
	AuthorityDirectoryEnvironment = "AUTHORITY_DIRECTORY"
	SecretAuthorityEnvironment    = "SECRET_AUTHORITY"
	SecretPathEnvironment         = "SECRET_PATH"
)

const (
	ListAuthorities    = "list_authorities"
	CreateAuthority    = "create_authority"
	GetAuthority       = "get_authority"
	ListCertificates   = "list_certificates"
	IssueCertificate   = "issue_certificate"
	GetCertificate     = "get_certificate"
	RevokeCertificate  = "revoke_certificate"
	SignRequest        = "sign_request"
	PendingPublication = "pending_publication"
	Publish            = "publish"
	RootCertificate    = "root_certificate"
	RevocationList     = "revocation_list"
	CheckCertificate   = "check_certificate"
)

const (
	PortParameter       = "port"
	ServerNameParameter = "server_name"
	UpgradeParameter    = "starttls"
	UpgradeMail         = "smtp"
	UpgradeDatabase     = "postgres"
	DefaultPort         = 443
	CheckTimeout        = 10 * time.Second
	MailGreeting        = "EHLO check.invalid\r\n"
	MailUpgrade         = "STARTTLS\r\n"
	MailReady           = "220"
	MailAccepted        = "250"
	MailOffer           = "STARTTLS"
	DatabaseRequest     = 80877103
	DatabaseAccepted    = 'S'
	FingerprintFormat   = "%02X"
	FingerprintJoin     = ":"
)

const (
	UpgradeUnknown   = "starttls %q is neither smtp nor postgres"
	MailRefused      = "mail server answered %q where %s was expected"
	MailOfferMissing = "mail server offers no STARTTLS"
	DatabaseRefused  = "database server refused TLS, answering %q"
	ChainEmpty       = "the server presented no certificate"
	AuthorityMissing = "no authority is held to verify against"
	LimitNotPositive = "a limit must be above zero"
	PortInvalid      = "port %d is outside 1 to 65535"
)

const (
	FieldRequired           = "%s is required"
	RequestNotArmored       = "signing request is not PEM-armored"
	RequestBlockMismatch    = "signing request holds a %s block, not a %s"
	RequestUnparsable       = "signing request: %v"
	RequestSignatureRefused = "signing request signature: %v"
)

const (
	IssuedMetric   = "certificate_issued_not_after"
	IssuedHelp     = "Unix time a certificate issued here expires, for every one neither revoked nor replaced"
	SerialLabel    = "serial"
	SubjectLabel   = "subject"
	AuthorityLabel = "authority"
	KindLabel      = "kind"
	GaugeInterval  = 5 * time.Minute
)

const (
	ServedMetric              = "certificate_served_not_after"
	ServedHelp                = "Unix time the certificate an endpoint presents expires"
	VerifiedMetric            = "certificate_served_verified"
	VerifiedHelp              = "Whether the chain an endpoint presents verifies for its name, from the public roots or this authority's: 1 when it does"
	AnsweredMetric            = "certificate_served_answered"
	AnsweredHelp              = "Whether an endpoint presented a certificate when it was last dialed: 1 when it did"
	TargetLabel               = "target"
	PortLabel                 = "port"
	CertificateLabel          = "certificate"
	CertificateNamespaceLabel = "certificate_namespace"
)

const ReplacesColumn = "replaces"
const (
	ReplacesUnknown   = "replaces %s, which was never issued here"
	ReplacesAuthority = "replaces %s, an authority - an authority rotates by revocation"
	ReplacesTaken     = "replaces %s, which %s already replaces"
	ValidDayNotNumber = "validity %q is not a whole number of days"
)

const (
	AuthorityParameter     = "authority"
	KindParameter          = "kind"
	CommonNameParameter    = "common_name"
	CountryParameter       = "country"
	ProvinceParameter      = "province"
	OrganizationParameter  = "organization"
	DomainParameter        = "permitted_domain"
	AddressParameter       = "permitted_address"
	PermittedKindParameter = "permitted_kind"
	HostParameter          = "host"
	SerialParameter        = "serial"
	RequestParameter       = "request"
	ValidYearParameter     = "valid_year"
	ValidDayParameter      = "valid_day"
	RevokedParameter       = "revoked"
	ExpiryCutoffParameter  = "expiry_cutoff"
	ReplacesParameter      = "replaces"
)

const (
	DashboardTitle        = "Dashboard"
	DashboardPath         = "/"
	AuthoritiesTitle      = "Authorities"
	AuthoritiesPath       = "/authorities"
	CertificatesTitle     = "Certificates"
	CertificatesPath      = "/certificates"
	CreateAuthorityTitle  = "Create authority"
	CreateAuthorityPath   = "/authorities/create"
	IssueCertificateTitle = "Issue certificate"
	IssueCertificatePath  = "/certificates/issue"
	PublishTitle          = "Publish"
	PublishPath           = "/publish"
	RootTitle             = "Root certificate"
	RootPath              = "/root"
)

const (
	CommonNameLabel   = "common name"
	CountryLabel      = "country"
	ProvinceLabel     = "province"
	OrganizationLabel = "organization"
)

const (
	FixtureProject            = 1
	FixtureClusterAuthority   = "cluster"
	FixtureRefusalOffer       = "offer"
	FixtureRefusalAnswer      = "answer"
	FixtureCountry            = "XX"
	FixtureProvince           = "Example Province"
	FixtureOrganization       = "Example"
	FixtureRootCommonName     = "Example Root CA"
	FixtureIssuingCommonName  = "Example Issuing CA"
	FixtureHost               = "service.example.org"
	FixtureCommonName         = "service"
	FixtureDomain             = "example.org"
	FixtureInternalDomain     = "internal"
	FixtureLocalDomain        = "local"
	FixtureAddress            = "192.0.2.0/24"
	FixturePermittedHost      = "192.0.2.10"
	FixtureForeignDomain      = "service.example.net"
	FixtureForeignHost        = "198.51.100.1"
	FixtureLocalHost          = "service.local"
	FixtureRequestHost        = "host.example.org"
	FixtureImpostor           = "impostor"
	FixtureAuthorityDirectory = "certificate"
	FixtureSecretPath         = "manifest/authority-secret.yaml"
	FixtureCodeAuthority      = "code"
	FixtureCodeCommonName     = "Example Code Signing CA"
	FixtureCodeDomain         = "invalid"
	FixtureSignerCommonName   = "builder"
	FixtureUnknownSerial      = "ffff"
)
