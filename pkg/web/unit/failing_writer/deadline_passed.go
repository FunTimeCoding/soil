package failing_writer

import (
	"net"
	"os"
)

func DeadlinePassed() error {
	return &net.OpError{Op: "write", Net: "tcp", Err: os.ErrDeadlineExceeded}
}
