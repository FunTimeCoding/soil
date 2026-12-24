package service

import (
	"context"
	gw2Constant "github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/raid/convert"
	"github.com/funtimecoding/soil/pkg/raid/elite"
	"github.com/funtimecoding/soil/pkg/system"
	"strings"
)

func (s *Service) EnrichFile(
	x context.Context,
	base string,
	name string,
) error {
	if !strings.HasSuffix(name, gw2Constant.DetailedWvWKillSuffix) {
		return nil
	}

	b, e := system.ReadBytes(base, name)

	if e != nil {
		return e
	}

	var f elite.Fight

	if g := notation.DecodeBytes(b, &f); g != nil {
		return g
	}

	statistics := convert.Statistics(&f)
	enriched, g := s.store.EnrichFight(
		x,
		name,
		convert.FightColumns(&f),
		statistics,
	)

	if g != nil || !enriched {
		return g
	}

	s.logger.Structured(
		"enriched_fight",
		"file",
		name,
		"players",
		len(statistics),
	)

	return nil
}
