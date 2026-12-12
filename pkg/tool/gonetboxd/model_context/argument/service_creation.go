package argument

type ServiceCreation struct {
	Name               string    `json:"name"`
	Device             string    `json:"device"`
	VirtualMachine     string    `json:"virtual_machine"`
	Protocol           string    `json:"protocol"`
	Ports              []float64 `json:"ports"`
	Addresses          []string  `json:"addresses"`
	Description        string    `json:"description"`
	DomainNameOverride string    `json:"domain_name_override"`
}
