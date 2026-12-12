package constant

import (
	"regexp"
	"time"
)

const (
	Query       = "query"
	QueryRange  = "query_range"
	Series      = "series"
	LabelValues = "label_values"
	LabelNames  = "label_names"
	QueryRules  = "query_rules"

	MetricDirectory    = "metric_directory"
	JobParameter       = "job"
	NamespaceParameter = "namespace"
	DirectoryQuery     = `count by (job, namespace, __name__) ({__name__=~".+"})`
	AlertUser          = "alert"
	RecordUser         = "record"
	DashboardUser      = "dash"
	InstancePeer       = "prometheus"
	LokiPeer           = "loki"
)

var (
	MacroPattern = regexp.MustCompile(
		`\$\{?__(rate_interval|interval|range)\}?`,
	)
	RangeVariablePattern = regexp.MustCompile(`\[\$\{?\w+\}?\]`)
)

const (
	MacroDuration = "5m"
	RangeDuration = "[5m]"
)

const DirectoryLifetime = time.Minute

var MetricTools = []string{
	Query,
	QueryRange,
	Series,
	LabelValues,
	LabelNames,
	QueryRules,
	MetricDirectory,
}

var SampleSuffixes = []string{"_bucket", "_count", "_sum"}

const (
	QueryLogs       = "query_logs"
	QueryLogMetric  = "query_log_metric"
	LogLabelNames   = "log_label_names"
	LogLabelValues  = "log_label_values"
	LogSeries       = "log_series"
	LogDefaultLimit = 100
)

var LogTools = []string{
	QueryLogs,
	QueryLogMetric,
	LogLabelNames,
	LogLabelValues,
	LogSeries,
}
