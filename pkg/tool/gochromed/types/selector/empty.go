package selector

func (s *Selector) Empty() bool {
	return s.Identifier == "" && s.Title == "" && s.Locator == ""
}
