package metric_convert

type SlimTSDB struct {
	NumSeries             int        `json:"num_series"`
	NumLabelPairs         int        `json:"num_label_pairs"`
	ChunkCount            int        `json:"chunk_count"`
	MetricSeriesCounts    []SlimStat `json:"series_count_by_metric_name,omitempty"`
	LabelValueCounts      []SlimStat `json:"label_value_count_by_label_name,omitempty"`
	LabelMemoryBytes      []SlimStat `json:"memory_in_bytes_by_label_name,omitempty"`
	LabelPairSeriesCounts []SlimStat `json:"series_count_by_label_value_pair,omitempty"`
}
