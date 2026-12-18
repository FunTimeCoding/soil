package metric_convert

import "github.com/prometheus/client_golang/api/prometheus/v1"

func TSDB(v v1.TSDBResult) *SlimTSDB {
	result := &SlimTSDB{
		NumSeries:     v.HeadStats.NumSeries,
		NumLabelPairs: v.HeadStats.NumLabelPairs,
		ChunkCount:    v.HeadStats.ChunkCount,
	}

	for _, s := range v.SeriesCountByMetricName {
		result.MetricSeriesCounts = append(
			result.MetricSeriesCounts,
			SlimStat{Name: s.Name, Value: s.Value},
		)
	}

	for _, s := range v.LabelValueCountByLabelName {
		result.LabelValueCounts = append(
			result.LabelValueCounts,
			SlimStat{Name: s.Name, Value: s.Value},
		)
	}

	for _, s := range v.MemoryInBytesByLabelName {
		result.LabelMemoryBytes = append(
			result.LabelMemoryBytes,
			SlimStat{Name: s.Name, Value: s.Value},
		)
	}

	for _, s := range v.SeriesCountByLabelValuePair {
		result.LabelPairSeriesCounts = append(
			result.LabelPairSeriesCounts,
			SlimStat{Name: s.Name, Value: s.Value},
		)
	}

	return result
}
