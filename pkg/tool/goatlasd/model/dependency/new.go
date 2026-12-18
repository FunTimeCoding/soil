package dependency

func New(
	job string,
	peer string,
	host string,
) *Dependency {
	return &Dependency{Job: job, Peer: peer, Target: host}
}
