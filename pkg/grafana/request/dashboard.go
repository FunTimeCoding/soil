package request

type Dashboard struct {
	Identifier    string   `json:"uid"`
	Title         string   `json:"title"`
	Tags          []string `json:"tags,omitempty"`
	Timezone      string   `json:"timezone"`
	Refresh       string   `json:"refresh"`
	SchemaVersion int      `json:"schemaVersion"`
	Panels        []*Panel `json:"panels"`
}
