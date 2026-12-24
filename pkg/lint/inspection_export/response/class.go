package response

type Class struct {
	Identifier string `xml:"id,attr"`
	Severity   string `xml:"severity,attr"`
}
