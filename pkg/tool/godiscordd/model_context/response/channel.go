package response

type Channel struct {
	Identifier string  `json:"id"`
	Name       string  `json:"name"`
	Type       string  `json:"type"`
	Parent     *string `json:"parent_id,omitempty"`
}
