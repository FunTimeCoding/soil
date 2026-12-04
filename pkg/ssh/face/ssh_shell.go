package face

type SSHShell interface {
	Send(b []byte) error
	Close()
}
