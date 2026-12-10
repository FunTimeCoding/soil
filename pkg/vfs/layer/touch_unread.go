package layer

func (l *Layer) touchUnread(path string) {
	if _, seen := l.originals[path]; seen || l.unread[path] {
		return
	}

	l.unread[path] = true
	l.order = append(l.order, path)
}
