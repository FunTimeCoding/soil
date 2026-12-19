package log_convert

type SlimSeriesResult struct {
	Series []map[string]string `json:"series"`
	Total  int                 `json:"total"`
}
