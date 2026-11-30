package request

type Header struct {
	Name  string `json:"name"`
	Value *Text  `json:"value"`
}
