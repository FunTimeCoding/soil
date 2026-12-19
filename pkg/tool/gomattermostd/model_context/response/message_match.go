package response

type MessageMatch struct {
	Identifier string   `json:"identifier"`
	Channel    string   `json:"channel"`
	Username   string   `json:"username"`
	Message    string   `json:"message"`
	CreateTime string   `json:"create_time"`
	FileIds    []string `json:"file_ids,omitempty"`
}
