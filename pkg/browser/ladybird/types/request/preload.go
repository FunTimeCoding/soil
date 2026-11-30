package request

type Preload struct {
	Declaration string     `json:"functionDeclaration"`
	Arguments   []*Channel `json:"arguments"`
}
