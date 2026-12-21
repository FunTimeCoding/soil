package single_line

import "strings"

func (l *Line) Render() string {
	return strings.Join(l.lines, l.separator)
}
