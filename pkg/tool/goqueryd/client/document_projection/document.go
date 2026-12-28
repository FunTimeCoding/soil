package document_projection

type Document struct {
	Path     string
	Body     string
	Metadata map[string][]string
}
