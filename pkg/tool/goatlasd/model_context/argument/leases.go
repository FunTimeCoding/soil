package argument

type Leases struct {
	Host      string `json:"host"`
	Unclaimed bool   `json:"unclaimed"`
}
