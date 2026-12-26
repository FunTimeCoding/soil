package gateway_listener

func (l *Listener) WithSecret(
	namespace string,
	name string,
) *Listener {
	l.SecretNamespace = namespace
	l.Secret = name

	return l
}
