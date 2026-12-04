package identity_server

import "time"

type grant struct {
	client    string
	redirect  string
	challenge string
	nonce     string
	scope     string
	issued    time.Time
	redeemed  bool
}
