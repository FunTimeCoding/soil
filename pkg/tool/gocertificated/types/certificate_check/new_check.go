package certificate_check

func NewCheck(
	host string,
	port int,
	serverName string,
	upgrade string,
) *Check {
	return &Check{
		Host:       host,
		Port:       port,
		ServerName: serverName,
		Upgrade:    upgrade,
		Chain:      []*Link{},
	}
}
