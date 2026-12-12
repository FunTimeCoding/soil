package argument

type ServiceChange struct {
	Identifier         float64    `json:"identifier"`
	Name               *string    `json:"name"`
	Protocol           *string    `json:"protocol"`
	Ports              *[]float64 `json:"ports"`
	Addresses          *[]string  `json:"addresses"`
	Description        *string    `json:"description"`
	DomainNameOverride *string    `json:"domain_name_override"`
}
