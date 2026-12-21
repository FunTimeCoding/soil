package ssh_server

type forwardPayload struct {
	Host       string
	Port       uint32
	OriginHost string
	OriginPort uint32
}
