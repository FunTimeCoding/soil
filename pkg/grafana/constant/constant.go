package constant

const (
	HostEnvironment     = "GRAFANA_HOST"
	PortEnvironment     = "GRAFANA_PORT"
	InsecureEnvironment = "GRAFANA_INSECURE"
	TokenEnvironment    = "GRAFANA_TOKEN"
)

const (
	BasePath      = "/api"
	DashboardType = "dash-db"
	SearchLimit   = 5000
)

const (
	IdentifierKey = "uid"
	TitleKey      = "title"
	TagsKey       = "tags"
)

const (
	PrometheusType  = "prometheus"
	LokiType        = "loki"
	MixedDatasource = "-- Mixed --"
	VariablePrefix  = "$"
)

const (
	StatPanel   = "stat"
	TablePanel  = "table"
	LogsPanel   = "logs"
	SeriesPanel = "timeseries"
)

const (
	GridWidth          = 24
	AbsoluteThreshold  = "absolute"
	ThresholdColorMode = "thresholds"
	TableFormat        = "table"
	DescendingOrder    = "Descending"
	NoDeduplication    = "none"
)

const (
	FilterTransformation   = "filterFieldsByName"
	OrganizeTransformation = "organize"
)

const DashboardKind = "dashboard"
const (
	FixtureToken   = "alfa"
	FixtureAccount = "bravo"
	FixtureEditor  = "charlie"
)
