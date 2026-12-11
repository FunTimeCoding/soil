package result

func NewRoute(destination string) *Route {
	return &Route{Destination: destination}
}
