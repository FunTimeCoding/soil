package identity_tester

type Reply struct {
	IdentifierToken string `json:"id_token"`
	RefreshToken    string `json:"refresh_token"`
	Error           string `json:"error"`
	Description     string `json:"error_description"`
	Codes           []int  `json:"error_codes"`
}
