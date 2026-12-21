package single_line

import "fmt"

func (l *Line) Format(
	format string,
	a ...any,
) {
	if len(a) > 0 {
		l.lines = append(l.lines, fmt.Sprintf(format, a...))
	} else {
		l.lines = append(l.lines, format)
	}
}
