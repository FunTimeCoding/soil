package constant

import (
	"github.com/funtimecoding/soil/pkg/identity"
	"regexp"
	"time"
)

var Identity = identity.New(
	"goladybirdd",
	"Ladybird browser bridge via WebDriver BiDi",
	"goladybirdd",
).WithInstructions(
	"Ladybird browser owned by the daemon - list its tabs, navigate, evaluate scripts, take screenshots. Its own profile, apart from the user's browser.",
)

const (
	CredentialPeer       = "gocredentiald"
	CredentialChannel    = "credential"
	CredentialQueue      = 16
	BlockedQueue         = 64
	CleanDelay           = 15 * time.Second
	SweepInterval        = time.Second
	ProfileWatchInterval = 5 * time.Second
	CredentialSecret     = 16
	OffersKind           = "offers"
	FillKind             = "fill"
	ShownAnswer          = "shown"
	FilledAnswer         = "filled"

	FixtureSecret     = "fixture-secret"
	FixtureCleanDelay = time.Second
)

const (
	WhitelistEntryKind = "whitelist entry"
	DomainColumn       = "domain"
	DomainCondition    = "domain = ?"

	CookieTable         = "Cookies"
	CookieDomainsQuery  = "SELECT DISTINCT domain FROM Cookies"
	CookieDeleteQuery   = "DELETE FROM Cookies WHERE domain = ?"
	CookiePathsQuery    = "SELECT DISTINCT domain, path FROM Cookies"
	CookieCountsQuery   = "SELECT domain, COUNT(*) FROM Cookies GROUP BY domain"
	CookiesCleanedEvent = "cookies_cleaned"

	WhitelistTitle = "Cookie whitelist"
	WhitelistPath  = "/"
	KeepPath       = "/whitelist/keep"
	ReleasePath    = "/whitelist/release"
	KeepForm       = "keep"
	DomainField    = "domain"

	CookiesTitle   = "Profile cookies"
	CookiesPath    = "/cookies"
	CookieKeepPath = "/cookies/keep"

	WhitelistEvent = "whitelist"
	CookiesEvent   = "cookies"
)

var BareDomain = regexp.MustCompile(`^[a-z0-9-]+(\.[a-z0-9-]+)*$`)

const (
	LadybirdPeer     = "ladybird browser"
	ProfileDirectory = "profile"

	DownloadDirectoryEnvironment = "LADYBIRD_DOWNLOAD_DIRECTORY"

	VisibleArgument = "visible"

	ListTabs   = "list_tabs"
	Navigate   = "navigate"
	Evaluate   = "evaluate"
	Screenshot = "screenshot"
	Snapshot   = "snapshot"
	Click      = "click"
	Fill       = "fill"
	Direct     = "direct"

	DocumentRole  = "document"
	SnapshotLimit = 20000

	NavigationWindow = 150 * time.Millisecond
	NavigationLimit  = 30 * time.Second
)
