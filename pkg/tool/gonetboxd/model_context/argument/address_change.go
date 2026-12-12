package argument

type AddressChange struct {
	Identifier  float64 `json:"identifier"`
	DomainName  *string `json:"domain_name"`
	Status      *string `json:"status"`
	Description *string `json:"description"`
}
