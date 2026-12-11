package certificate_check

type Check struct {
	Host             string  `json:"host"`
	Port             int     `json:"port"`
	ServerName       string  `json:"server_name"`
	Upgrade          string  `json:"starttls,omitempty"`
	Chain            []*Link `json:"chain"`
	PublicVerified   bool    `json:"public_verified"`
	PublicFailure    string  `json:"public_failure,omitempty"`
	InternalVerified bool    `json:"internal_verified"`
	InternalFailure  string  `json:"internal_failure,omitempty"`
	Record           *Match  `json:"record,omitempty"`
	Failure          string  `json:"failure,omitempty"`
}
