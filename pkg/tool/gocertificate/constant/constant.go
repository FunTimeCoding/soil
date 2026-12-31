package constant

import "github.com/funtimecoding/soil/pkg/identity"

var Identity = identity.New(
	"gocertificate",
	"Certificate authority: the root's key stays here, gocertificated has the rest",
	"gocertificate <command>",
)

const (
	RootUsage    = "root"
	RequestUsage = "request <name>"
	SignUsage    = "sign [name]"
	DiscardUsage = "discard <name>"
	ListUsage    = "list"
	CheckUsage   = "check <host>"
)

const (
	CommonNameFlag   = "common-name"
	CountryFlag      = "country"
	ProvinceFlag     = "province"
	OrganizationFlag = "organization"
	DomainFlag       = "domain"
	AddressFlag      = "address"
	YearFlag         = "year"
	PortFlag         = "port"
	ServerNameFlag   = "server-name"
	UpgradeFlag      = "starttls"
)

const KeySize = 1 << 16
const (
	RootLive         = "%s already has a root, valid until %s"
	KeyShown         = "the key would be shown on the screen, pipe it: gocertificate root ... | pbcopy"
	KeyTyped         = "the key is read from standard input, pipe it: pbpaste | gocertificate sign"
	KeyTooLong       = "standard input is longer than a key"
	RootUnstored     = "nothing is registered, the key just printed is of no use"
	RootLost         = "the root is not registered and its key of no use, start again: %w"
	RequestAbsent    = "no request is open"
	RequestAmbiguous = "several requests are open, name one: %s"
	RequestUnknown   = "no open request is named %s"
	SignDeclined     = "nothing is signed"
)
