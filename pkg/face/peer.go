package face

type Peer interface {
	Name() string
	Unavailable() error
}
