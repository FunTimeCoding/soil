package face

type PeerOutcomes interface {
	Outcomes() map[string]uint64
}
