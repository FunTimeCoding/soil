package link

func (l *Link) Close() error {
	l.stop()

	return l.Conn.Close()
}
