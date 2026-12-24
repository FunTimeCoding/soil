package feed

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/domain/probe_snapshot"
)

func (s *Service) store(
	x context.Context,
	host string,
	output string,
) error {
	probed, e := probe_snapshot.Parse(output)

	if e != nil {
		return e
	}

	snapshot, f := convert.ProbeSnapshot(probed)

	if f != nil {
		return f
	}

	v, packages := convert.Snapshot(host, snapshot)

	return s.system.Put(x, v, packages)
}
