package credential

type Credential struct {
	Identifier string `json:"identifier"`
	Secret     string `json:"secret,omitempty"`
	Notice     string `json:"notice,omitempty"`
}
