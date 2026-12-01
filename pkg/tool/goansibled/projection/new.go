package projection

func New() *Projection {
	return &Projection{notified: map[string]bool{}}
}
