package gateway_route

type Route struct {
	Namespace string
	Name      string
	Hosts     []string
	Parents   []*Parent
}
