package gateway_listener

type Listener struct {
	Namespace       string
	Gateway         string
	Name            string
	Host            string
	Port            int
	SecretNamespace string
	Secret          string
}
