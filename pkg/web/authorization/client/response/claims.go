package response

type Claims struct {
	Name               string `json:"name"`
	PreferredUsername  string `json:"preferred_username"`
	Email              string `json:"email"`
	AuthenticationTime int64  `json:"auth_time"`
}
