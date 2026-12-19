package signed_user

import "time"

type User struct {
	Subject            string    `json:"subject"`
	Name               string    `json:"name"`
	PreferredUsername  string    `json:"preferred_username"`
	Mail               string    `json:"mail"`
	Expiry             time.Time `json:"expiry"`
	AuthenticationTime time.Time `json:"authentication_time"`
}
