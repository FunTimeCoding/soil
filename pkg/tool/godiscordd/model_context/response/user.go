package response

type User struct {
	Identifier string  `json:"id"`
	Username   string  `json:"username"`
	Nickname   *string `json:"nickname,omitempty"`
}
