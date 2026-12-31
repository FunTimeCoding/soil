package gocertificate

type AuthoritySummary struct {
	Name            string   `json:"name"`
	Kind            string   `json:"kind"`
	CommonName      string   `json:"common_name"`
	KeyPlace        string   `json:"key_place"`
	PermittedDomain []string `json:"permitted_domain,omitempty"`
	End             string   `json:"end"`
}
