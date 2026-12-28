package document_projection

func NewDocument(
	path string,
	body string,
	metadata map[string][]string,
) *Document {
	return &Document{Path: path, Body: body, Metadata: metadata}
}
