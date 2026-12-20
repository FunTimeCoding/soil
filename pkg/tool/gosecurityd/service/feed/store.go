package feed

import (
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/convert"
	"github.com/funtimecoding/soil/pkg/tool/gosecurityd/domain/probe_snapshot"
)

func (s *Service) store(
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

	return s.system.Put(convert.Snapshot(host, snapshot))
}
