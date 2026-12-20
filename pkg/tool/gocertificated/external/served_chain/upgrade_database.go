package served_chain

import (
	"encoding/binary"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"io"
	"net"
)

func upgradeDatabase(c net.Conn) error {
	request := make([]byte, 8)
	binary.BigEndian.PutUint32(request[0:4], 8)
	binary.BigEndian.PutUint32(request[4:8], constant.DatabaseRequest)

	if _, e := c.Write(request); e != nil {
		return e
	}

	answer := make([]byte, 1)

	if _, e := io.ReadFull(c, answer); e != nil {
		return e
	}

	if answer[0] != constant.DatabaseAccepted {
		return fmt.Errorf(constant.DatabaseRefused, string(answer))
	}

	return nil
}
