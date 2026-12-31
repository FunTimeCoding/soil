package gocertificate

type RequestSummary struct {
	Name            string   `json:"name"`
	CommonName      string   `json:"common_name"`
	PermittedDomain []string `json:"permitted_domain"`
	ValidYear       int      `json:"valid_year"`
	Requested       string   `json:"requested"`
}
