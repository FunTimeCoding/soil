package argument

type CheckCertificate struct {
	Host       string   `json:"host"`
	Port       *float64 `json:"port"`
	ServerName string   `json:"server_name"`
	Upgrade    string   `json:"starttls"`
}
