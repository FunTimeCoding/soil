package constant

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
	InstancePeer       = "prometheus"
)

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
