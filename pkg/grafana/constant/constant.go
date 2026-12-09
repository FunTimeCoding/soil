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
)

const (
	PrometheusType = "prometheus"
	LokiType       = "loki"
)

const (
	StatPanel  = "stat"
	TablePanel = "table"
	LogsPanel  = "logs"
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

const FixtureToken = "alfa"
