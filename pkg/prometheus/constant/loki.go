package constant

const (
	LokiHostEnvironment      = "LOKI_HOST"
	LokiUserEnvironment      = "LOKI_USER"
	LokiPasswordEnvironment  = "LOKI_PASSWORD"
	LokiNamespaceEnvironment = "LOKI_NAMESPACE"
	LokiExcludeEnvironment   = "LOKI_EXCLUDE"
	LokiPortEnvironment      = "LOKI_PORT"
	LokiInsecureEnvironment  = "LOKI_INSECURE"
)

const (
	Success = "success"

	LokiBase             = "/loki/api/v1"
	LokiLabel            = "/label"
	LokiLabels           = "/labels"
	LokiPush             = "/push"
	LokiQuery            = "/query"
	LokiQueryRange       = "/query_range"
	LokiSeries           = "/series"
	LokiStatistic        = "/index/stats"
	LokiValues           = "/values"
	LokiBuildInformation = "/status/buildinfo"
	LokiStreamLabel      = "stream"
	LokiMatchParameter   = "match[]"

	Stdout           = "stdout"
	Stderr           = "stderr"
	LokiMaximumLimit = 5000
)

const (
	LokiTextType     = "text"
	LokiNotationType = "json"
	SlogMessage      = "msg"
)

const LokiMarkupOpenings = "<{["
