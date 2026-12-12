package log_convert

type SlimLogResult struct {
	Entries []*SlimEntry `json:"entries"`
	Limited bool         `json:"limited,omitzero"`
}
