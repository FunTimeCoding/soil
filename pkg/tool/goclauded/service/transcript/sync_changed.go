package transcript

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/external/transcript_sweep"
)

func (s *Service) SyncChanged(
	x context.Context,
	identifier string,
	sourcePath string,
) {
	if sourcePath != "" && transcript_sweep.SyncFile(sourcePath, s.harbor) {
		s.logger.Structured(
			"source_file_shrunk",
			constant.Identifier,
			identifier,
		)
	}

	s.EnrichSession(x, identifier)
}
