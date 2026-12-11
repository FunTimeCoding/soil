package certificate_check

import "time"

type Match struct {
	Serial    string     `json:"serial"`
	Name      string     `json:"name,omitempty"`
	Kind      string     `json:"kind"`
	Issuer    string     `json:"issuer"`
	Revoked   *time.Time `json:"revoked_at,omitempty"`
	Published *time.Time `json:"published_at,omitempty"`
}
