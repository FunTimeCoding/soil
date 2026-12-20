package board_definition

func (d *Definition) HasWidget(name string) bool {
	for _, v := range d.Entries() {
		if v.Widget == name {
			return true
		}
	}

	return false
}
