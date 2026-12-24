package response

type List struct {
	Identifier  int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Visibility  int    `json:"visibility"`
	CreateTime  string `json:"created_at"`
	UpdateTime  string `json:"updated_at"`
}
