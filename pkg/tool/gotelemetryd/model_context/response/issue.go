package response

type Issue struct {
	Identifier uint   `json:"identifier"`
	Title      string `json:"title"`
	Level      string `json:"level"`
	Service    string `json:"service"`
	Count      int64  `json:"count"`
	FirstTime  string `json:"first_time"`
	LastTime   string `json:"last_time"`
}
