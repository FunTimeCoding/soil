package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/raid/convert"
	"github.com/funtimecoding/soil/pkg/raid/elite"
	"github.com/funtimecoding/soil/pkg/system"
	"path/filepath"
	"time"
)

func (s *Service) enrichFight(
	x context.Context,
	name string,
	report string,
	written time.Time,
) error {
	file := filepath.Base(report)
	b, e := system.ReadBytes(filepath.Dir(report), file)

	if e != nil {
		return e
	}

	var f elite.Fight

	if g := notation.DecodeBytes(b, &f); g != nil {
		s.unreadable[report] = written

		return unexpected.Format("report %s is unreadable: %v", file, g)
	}

	delete(s.unreadable, report)
	statistics := convert.Statistics(&f)

	if g := s.store.EnrichFight(
		x,
		name,
		convert.FightColumns(&f),
		statistics,
	); g != nil {
		return g
	}

	s.signalEnrichment()
	s.logger.Structured(
		"enriched_fight",
		"file",
		file,
		"players",
		len(statistics),
	)

	return nil
}
