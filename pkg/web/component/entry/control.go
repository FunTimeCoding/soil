package entry

import "maragu.dev/gomponents"

func (e *Entry) Control(n ...gomponents.Node) *Entry {
	e.controls = append(e.controls, n...)

	return e
}
