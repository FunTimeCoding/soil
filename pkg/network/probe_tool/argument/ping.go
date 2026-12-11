package argument

type Ping struct {
	Host  string   `json:"host"`
	Count *float64 `json:"count"`
}
