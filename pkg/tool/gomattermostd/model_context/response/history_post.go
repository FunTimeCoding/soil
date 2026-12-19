package response

type HistoryPost struct {
	Identifier     string   `json:"id"`
	Username       string   `json:"username"`
	Message        string   `json:"message"`
	CreateTime     string   `json:"create_time"`
	RootIdentifier *string  `json:"root_id,omitempty"`
	FileIds        []string `json:"file_ids,omitempty"`
}
