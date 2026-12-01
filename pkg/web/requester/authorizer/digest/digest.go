package digest

import "sync"

type Digest struct {
	user     string
	password string
	mutex    sync.Mutex
	realm    string
	nonce    string
	opaque   string
	count    int
}
