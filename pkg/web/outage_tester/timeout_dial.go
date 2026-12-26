package outage_tester

import (
	"net"
	"os"
)

func TimeoutDial() error {
	return &net.OpError{Op: "dial", Net: "tcp", Err: os.ErrDeadlineExceeded}
}
