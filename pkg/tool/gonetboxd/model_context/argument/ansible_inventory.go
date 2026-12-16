package argument

type AnsibleInventory struct {
	Field  string `json:"field"`
	Site   string `json:"site"`
	Tenant string `json:"tenant"`
}
