package result

type Caller struct {
	Kind     string `json:"kind"`
	Package  string `json:"package"`
	Function string `json:"function"`
	Count    int    `json:"count"`
}
