package response

type Problem struct {
	File        string `xml:"file"`
	Line        int    `xml:"line"`
	Class       *Class `xml:"problem_class"`
	Description string `xml:"description"`
	Element     string `xml:"highlighted_element"`
}
