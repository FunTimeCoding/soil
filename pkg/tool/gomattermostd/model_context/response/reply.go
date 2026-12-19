package response

type Reply struct {
	Identifier string   `json:"id"`
	Username   string   `json:"username"`
	Message    string   `json:"message"`
	CreateTime string   `json:"create_time"`
	FileIds    []string `json:"file_ids,omitempty"`
}
