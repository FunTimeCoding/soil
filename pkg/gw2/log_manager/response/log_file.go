package response

type LogFile struct {
	Version int            `json:"Version"`
	Logs    map[string]any `json:"LogsByFilename"`
}
