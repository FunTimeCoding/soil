package transcript

import "github.com/funtimecoding/soil/pkg/tool/goclauded/external/transcript_sweep"

func (s *Service) Sweep() *transcript_sweep.Result {
	return transcript_sweep.Run(s.sources(), s.harbor)
}
