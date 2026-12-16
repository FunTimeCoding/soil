package closing_daemon

func New(port func() int) *Daemon {
	return &Daemon{port: port}
}
