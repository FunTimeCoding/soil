package closing_daemon

type Daemon struct {
	port      func() int
	Closed    bool
	Answering bool
}
