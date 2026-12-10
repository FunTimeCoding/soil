package panel

func New(query string) *Panel {
	return &Panel{Query: query}
}
