package response

type Note struct {
	Identifier     int    `json:"id"`
	LinkIdentifier int    `json:"link_id"`
	Text           string `json:"note"`
	Visibility     int    `json:"visibility"`
	CreateTime     string `json:"created_at"`
	UpdateTime     string `json:"updated_at"`
}
