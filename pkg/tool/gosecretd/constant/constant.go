package constant

import (
	"github.com/funtimecoding/soil/pkg/identity"
	"time"
)

var Identity = identity.New(
	"gosecretd",
	"Infrastructure secrets kept in OpenBao",
	"gosecretd",
).WithInstructions(
	"Infrastructure secrets in OpenBao, one path per Kubernetes Secret: <namespace>/<secret-name>, its keys the Secret's own keys. Values stay masked; reveal_secret returns one key per call. put_secret merges keys into a secret and never removes any; remove_secret_key removes one.",
)

const (
	Status          = "status"
	ListSecrets     = "list_secrets"
	ShowSecret      = "show_secret"
	RevealSecret    = "reveal_secret"
	PutSecret       = "put_secret"
	RemoveSecretKey = "remove_secret_key"
	DeleteSecret    = "delete_secret"
	HoldsKeysFormat = "%s still holds %s; remove its keys first"
)

const (
	PathParameter   = "path"
	ValuesParameter = "values"
)

const (
	KeyKind       = "secret key"
	Folder        = "/"
	ParentSegment = ".."
)

const (
	WatchInterval  = time.Minute
	SealedGauge    = "openbao_sealed"
	SealedHelp     = "Whether OpenBao reports itself sealed, 1 when sealed."
	ReachableGauge = "openbao_reachable"
	ReachableHelp  = "Whether OpenBao answered its health check, 1 when it did."
)

const OpenbaoPeer = "openbao upstream"
const (
	AuthorityPath              = "/api/authority/"
	AuthorityMountEnvironment  = "AUTHORITY_MOUNT"
	AuthorityCallerEnvironment = "AUTHORITY_CALLER"
	AuthorityMissing           = "no authority is configured"
	CommonNameMissing          = "a common name is required"
	CertificateMissing         = "a certificate is required"
	KeyMissing                 = "a key is required"
	KeyMalformed               = "a key is one name, not a path"
	PathSign                   = "/.%"
	IssuerKind                 = "issuer"
	IssuerSought               = "with this certificate and its key"
	FixtureMount               = "mount"
	FixtureAccountToken        = "alfa-identity"
	FixtureCaller              = "bravo/charlie"
)
