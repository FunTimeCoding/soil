package certificate_check

import "time"

type Link struct {
	Subject          string    `json:"subject"`
	Issuer           string    `json:"issuer"`
	Serial           string    `json:"serial"`
	NotBefore        time.Time `json:"not_before"`
	NotAfter         time.Time `json:"not_after"`
	DaysLeft         int       `json:"days_left"`
	Host             []string  `json:"host,omitempty"`
	Fingerprint      string    `json:"fingerprint"`
	Authority        bool      `json:"authority"`
	KeyUsage         []string  `json:"key_usage,omitempty"`
	ExtendedKeyUsage []string  `json:"extended_key_usage,omitempty"`
	PermittedDomain  []string  `json:"permitted_domain,omitempty"`
	PermittedAddress []string  `json:"permitted_address,omitempty"`
}
