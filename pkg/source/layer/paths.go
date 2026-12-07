package layer

import "slices"

func (l *Layer) Paths() []string {
	return slices.Clone(l.order)
}
