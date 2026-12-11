package certificate_check

import "time"

func NewMatch(
	serial string,
	name string,
	kind string,
	issuer string,
	revoked *time.Time,
	published *time.Time,
) *Match {
	return &Match{
		Serial:    serial,
		Name:      name,
		Kind:      kind,
		Issuer:    issuer,
		Revoked:   revoked,
		Published: published,
	}
}
