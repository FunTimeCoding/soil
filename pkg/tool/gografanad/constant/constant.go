package constant

import (
	"github.com/funtimecoding/soil/pkg/identity"
	"regexp"
	"time"
)

var IdentifierPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,40}$`)
var Identity = identity.New(
	"gografanad",
	"Grafana dashboards written from files",
	"gografanad [flags]",
)

const (
	DirectoryArgument    = "dashboard-directory"
	DirectoryEnvironment = "DASHBOARD_DIRECTORY"
	DirectoryUsage       = "Directory of dashboard files, one per dashboard"
	FileExtension        = ".yaml"
	PeerName             = "grafana"
	ApplyInterval        = time.Minute
)

const (
	IdentifierAttribute = "identifier"
	TitleAttribute      = "title"
)

const (
	FixturePrometheus     = "prometheus-alfa"
	FixtureLoki           = "loki-alfa"
	FixtureModelExtension = ".json"
	FixtureAddress        = "grafana.test:3000"
	FixtureProbe          = 10 * time.Millisecond
)

const (
	StatKind  = "stat"
	TableKind = "table"
	LogsKind  = "logs"
)

const (
	StatWidth   = 6
	StatHeight  = 4
	TableHeight = 8
	LogsHeight  = 24
)

const (
	Refresh       = "30s"
	Timezone      = "browser"
	SchemaVersion = 38
	BaseColor     = "green"
	Reference     = "A"
)
