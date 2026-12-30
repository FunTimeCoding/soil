package constant

import "time"

const (
	HostEnvironment     = "OPENBAO_HOST"
	PortEnvironment     = "OPENBAO_PORT"
	InsecureEnvironment = "OPENBAO_INSECURE"
	RoleEnvironment     = "OPENBAO_ROLE"
)

const (
	Mount            = "secret"
	MetadataFormat   = "%s/metadata/%s"
	KeysField        = "keys"
	ListParameter    = "list"
	ListMethod       = "LIST"
	TokenPath        = "/var/run/secrets/kubernetes.io/serviceaccount/token"
	RequestTimeout   = 10 * time.Second
	SecretKind       = "secret"
	NotReady         = "openbao at %s is sealed or not initialized"
	RenewDenominator = 4
)

const (
	PathKind          = "path"
	GeneratePath      = "intermediate/generate/internal"
	SignedPath        = "intermediate/set-signed"
	DefaultIssuerPath = "config/issuers"
	IssuersPath       = "issuers"
	IssuerPath        = "issuer"
	KeyPath           = "key"
)

const (
	CommonNameField    = "common_name"
	KeyTypeField       = "key_type"
	KeyBitField        = "key_bits"
	RequestField       = "csr"
	KeyIdentifierField = "key_id"
	CertificateField   = "certificate"
	IssuerKeyField     = "mapping"
	DefaultField       = "default"
	KeyType            = "ec"
	KeyBit             = 256
)
