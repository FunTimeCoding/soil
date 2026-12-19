package response

type CertificateSummary struct {
	Name       string `json:"name"`
	Namespace  string `json:"namespace"`
	DnsNames   string `json:"dns_names"`
	Ready      string `json:"ready"`
	Expires    string `json:"expires"`
	ExpireTime string `json:"expire_time"`
	Renewal    string `json:"renewal,omitempty"`
}
