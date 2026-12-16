package style_sheet

func Parse(css string) []*Rule {
	return parseRules(blankComments(css), 0)
}
