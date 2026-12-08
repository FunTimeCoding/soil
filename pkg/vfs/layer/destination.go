package layer

import "maps"

func (l *Layer) Destination(path string) string {
	moves := map[string]string{}

	for _, c := range l.stack() {
		maps.Copy(moves, c.moves)
	}

	for range len(moves) {
		to, moved := moves[path]

		if !moved {
			break
		}

		path = to
	}

	return path
}
