package response

type Tag struct {
	Identifier int    `json:"id"`
	Name       string `json:"name"`
	Visibility int    `json:"visibility"`
	CreateTime string `json:"created_at"`
	UpdateTime string `json:"updated_at"`
}
