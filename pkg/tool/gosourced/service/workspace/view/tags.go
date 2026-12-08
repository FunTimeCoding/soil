package view

func (v *View) Tags(directory string) []string {
	return v.Snapshot(directory).Graph().Tags
}
