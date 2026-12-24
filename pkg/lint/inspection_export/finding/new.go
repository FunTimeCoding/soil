package finding

func New(
	path string,
	line int,
	inspection string,
) *Finding {
	return &Finding{Path: path, Line: line, Inspection: inspection}
}
