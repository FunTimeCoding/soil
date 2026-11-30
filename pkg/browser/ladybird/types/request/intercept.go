package request

type Intercept struct {
	Phases   []string `json:"phases"`
	Contexts []string `json:"contexts"`
}
