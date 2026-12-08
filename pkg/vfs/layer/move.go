package layer

import "github.com/funtimecoding/soil/pkg/errors"

func (l *Layer) Move(
	from string,
	to string,
) {
	l.moves[from] = to
	source, onDisk := l.diskSource(from)

	if !onDisk {
		content, e := l.Read(from)
		errors.PanicOnError(e)
		l.Write(to, content)
		l.Remove(from)

		return
	}

	l.touchUnread(from)
	l.touchUnread(to)
	delete(l.written, to)
	delete(l.removed, to)
	l.renamed[to] = source
	delete(l.renamed, from)
	delete(l.written, from)
	l.removed[from] = true
	l.writes++
}
