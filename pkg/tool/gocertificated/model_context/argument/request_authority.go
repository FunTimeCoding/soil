package argument

type RequestAuthority struct {
	Name             string   `json:"name"`
	Request          string   `json:"request"`
	CommonName       string   `json:"common_name"`
	PermittedDomain  []string `json:"permitted_domain"`
	PermittedAddress []string `json:"permitted_address"`
	PermittedKind    []string `json:"permitted_kind"`
	ValidYear        float64  `json:"valid_year"`
}
