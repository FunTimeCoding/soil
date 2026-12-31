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

const (
	ForgePeer = "gitlab forge"
	VaultPeer = "gosecretd"
)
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
	HostEnvironment     = "GOCERTIFICATE_HOST"
	PortEnvironment     = "GOCERTIFICATE_PORT"
	InsecureEnvironment = "GOCERTIFICATE_INSECURE"
	TokenEnvironment    = "GOCERTIFICATE_TOKEN"
)

const (
	AuthorityDirectoryEnvironment = "AUTHORITY_DIRECTORY"
	SecretAuthorityEnvironment    = "SECRET_AUTHORITY"
	SecretPathEnvironment         = "SECRET_PATH"
	VaultAuthorityEnvironment     = "VAULT_AUTHORITY"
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
	RegisterRoot       = "register_root"

	RequestAuthority        = "request_authority"
	ListAuthorityRequests   = "list_authority_requests"
	CompleteAuthority       = "complete_authority"
	DiscardAuthorityRequest = "discard_authority_request"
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
	KeyNotArmored            = "key is not a PEM-armored private key"
	KeyNotAlone              = "key is followed by something else, send it alone"
	KeyUnparsable            = "key cannot be read"
	KeyCannotSign            = "key cannot sign"
	KeyOtherAuthority        = "key is not the one of this authority"
	CertificateNotArmored    = "certificate is not PEM-armored"
	CertificateBlockMismatch = "certificate holds a %s block, not a %s"
	CertificateNotAlone      = "certificate is followed by something else, send it alone"
	CertificateUnparsable    = "certificate: %v"
	RootNotAuthority         = "certificate is not an authority that signs others"
	RootIssuedElsewhere      = "certificate is issued by another, a root issues itself"
	RootSignatureRefused     = "root signature: %v"
	RootNotValidNow          = "root is not valid now"
	AuthorityLive            = "authority already live: %s"
	AuthorityKeyAbsent       = "authority %s is held without its key, it signs elsewhere"
	SerialRecorded           = "certificate already recorded: %s"
)

const (
	RequestKind               = "authority request"
	RequestOpen               = "a request for %s is already open"
	RequestGone               = "the request for %s is no longer open as it was signed"
	RequestNameRoot           = "a root is registered, not requested"
	ForeignDomain             = "the root does not permit the domain %s"
	ForeignAddress            = "the root does not permit the address %s"
	CompletionForeign         = "certificate is not signed by the live root: %v"
	CompletionOtherKey        = "certificate is for another key than the request"
	CompletionOtherName       = "certificate names %q, the request %q"
	CompletionNoAuthority     = "certificate is not an intermediate that ends the chain"
	CompletionOtherConstraint = "certificate does not carry exactly the constraints requested"
	CompletionOtherKind       = "certificate does not carry exactly the leaf kinds requested"
	CompletionNotValidNow     = "certificate is not valid now"
	CompletionTooLong         = "certificate is valid longer than the %d years requested"
)

const (
	CommonNameGiven  = "the signing request names the common name, send one of the two"
	RequestGiven     = "the key of %s lives in the vault, which makes the request, send a common name"
	VaultCreation    = "the key of %s lives in the vault, request it instead"
	PublisherMissing = "publishing needs gitlab, which is not configured"
	VaultMissing     = "the key of %s lives in the vault, which is not configured"
	VaultKeyGone     = "the vault no longer has the key requested for %s, discard the request"
	VaultIssuerGone  = "the vault has no usable issuer for the live authority"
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
	NameParameter          = "name"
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
	CertificateParameter   = "certificate"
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
	NameLabel         = "name"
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
	FixtureForeignLongHost    = "2001:db8::1"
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
