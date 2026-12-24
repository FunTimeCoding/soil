package stall_client

import (
	"crypto/x509"
	"github.com/prometheus/client_golang/prometheus"
	"time"
)

type Builder struct {
	untrusted bool
	roots     *x509.CertPool
	browser   bool
	long      bool
	timeout   time.Duration
	verbose   bool
	basic     bool
	user      string
	password  string
	bearer    bool
	token     string
	headers   map[string]string
	sendPing  time.Duration
	ping      time.Duration
	observer  prometheus.ObserverVec
	socket    string
	traced    bool
}
