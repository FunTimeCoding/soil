package process_supervisor

import (
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/external/child_process"
	"github.com/funtimecoding/soil/pkg/tool/goprocessd/types/procfile_entry"
)

func (s *Supervisor) ReloadProcfile() error {
	s.commandMutex.Lock()
	defer s.commandMutex.Unlock()
	entries, e := procfile_entry.Parse(s.procfilePath)

	if e != nil {
		return e
	}

	existing := s.snapshotProcesses()
	current := make(map[string]*child_process.Process, len(existing))

	for _, p := range existing {
		current[p.Name] = p
	}

	wanted := make(map[string]procfile_entry.Entry, len(entries))

	for _, entry := range entries {
		wanted[entry.Name] = entry

		if len(entry.Name) > s.maxNameWidth {
			s.maxNameWidth = len(entry.Name)
		}
	}

	var result []*child_process.Process

	for _, p := range existing {
		entry, exists := wanted[p.Name]

		if !exists {
			if f := p.Stop(); f != nil {
				return f
			}

			continue
		}

		if p.Command != entry.Command {
			if f := p.Stop(); f != nil {
				return f
			}

			replacement := child_process.Replace(p, entry.Command)

			if e := s.spawn(replacement); e != nil {
				return e
			}

			result = append(result, replacement)

			continue
		}

		result = append(result, p)
	}

	for _, entry := range entries {
		if current[entry.Name] != nil {
			continue
		}

		p := child_process.New(
			entry.Name,
			entry.Command,
			len(result),
			s.maxNameWidth,
		)

		if e := s.spawn(p); e != nil {
			return e
		}

		result = append(result, p)
	}

	s.setProcesses(result)

	return nil
}
