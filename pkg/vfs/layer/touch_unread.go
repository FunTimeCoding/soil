package layer

func (l *Layer) touchUnread(path string) {
	if _, seen := l.original[path]; seen || l.unread[path] {
		return
	}

	l.unread[path] = true
	l.order = append(l.order, path)
}
