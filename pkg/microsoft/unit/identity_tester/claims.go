package identity_tester

type Claims struct {
	Subject           string  `json:"sub"`
	Object            string  `json:"oid"`
	Tenant            string  `json:"tid"`
	Name              string  `json:"name"`
	PreferredUsername string  `json:"preferred_username"`
	Email             *string `json:"email"`
	Nonce             string  `json:"nonce"`
	Version           string  `json:"ver"`
}
