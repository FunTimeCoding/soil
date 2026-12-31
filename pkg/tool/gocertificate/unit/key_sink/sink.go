package key_sink

import "bytes"

type Sink struct {
	bytes.Buffer
	Closed bool
}
