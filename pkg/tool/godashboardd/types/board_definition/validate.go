package board_definition

import "fmt"

func (d *Definition) validate() {
	seen := map[string]bool{}

	for _, v := range d.Entries() {
		if v.Label == "" {
			panic("entry without label")
		}

		if seen[v.Label] {
			panic(fmt.Sprintf("duplicate entry label: %s", v.Label))
		}

		seen[v.Label] = true
	}
}
