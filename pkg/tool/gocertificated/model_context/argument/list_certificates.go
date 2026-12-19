package argument

type ListCertificates struct {
	Authority    string  `json:"authority"`
	Kind         string  `json:"kind"`
	ExpiryCutoff string  `json:"expiry_cutoff"`
	Revoked      *bool   `json:"revoked"`
	Limit        float64 `json:"limit"`
}
