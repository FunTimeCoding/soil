package request

type LogsOptions struct {
	ShowTime      bool   `json:"showTime"`
	Wrap          bool   `json:"wrapLogMessage"`
	Details       bool   `json:"enableLogDetails"`
	SortOrder     string `json:"sortOrder"`
	Deduplication string `json:"dedupStrategy"`
}
