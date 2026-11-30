package service

import (
	gw2Constant "github.com/funtimecoding/soil/pkg/gw2/constant"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/raid/elite"
	"github.com/funtimecoding/soil/pkg/system"
	"strings"
)

func (s *Service) EnrichFile(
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

	enriched, players := s.store.EnrichFight(name, &f)

	if !enriched {
		return nil
	}

	s.logger.Structured("enriched_fight", "file", name, "players", players)

	return nil
}
