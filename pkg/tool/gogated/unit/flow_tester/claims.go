package flow_tester

type Claims struct {
	Subject           string  `json:"sub"`
	Name              string  `json:"name"`
	PreferredUsername string  `json:"preferred_username"`
	Email             *string `json:"email"`
	EmailVerified     *bool   `json:"email_verified"`
}
