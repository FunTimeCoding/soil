package usage

import (
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/example/common"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/claude/pricing"
	"github.com/funtimecoding/soil/pkg/system"
	"sort"
	"time"
)

func Debug() {
	c := claude.New(system.Home())
	sessions := c.Sessions()
	var all []*common.Timestamped

	for _, s := range sessions {
		for _, entry := range c.UsageEntries(s.Identifier) {
			t := common.ParseTimestamp(entry.Timestamp)

			if t.IsZero() {
				continue
			}

			all = append(all, common.New(t, entry))
		}
	}

	sort.Slice(
		all,
		func(i, j int) bool {
			return all[i].Time.Before(all[j].Time)
		},
	)
	console.Format("Total entries across all sessions: %d\n\n", len(all))
	window := 5 * time.Hour
	console.Line("Gaps >= 1h in last 24h:")
	cutoff24 := now().Add(-24 * time.Hour)

	for i := 1; i < len(all); i++ {
		if all[i].Time.Before(cutoff24) {
			continue
		}

		gap := all[i].Time.Sub(all[i-1].Time)

		if gap >= time.Hour {
			marker := ""

			if gap >= window {
				marker = " *** BLOCK BREAK ***"
			}

			console.Format(
				"  %s → %s  gap=%s%s\n",
				all[i-1].Time.Format("Jan 02 15:04"),
				all[i].Time.Format("15:04"),
				gap.Truncate(time.Second),
				marker,
			)
		}
	}

	console.Line()
	block := findActiveBlock(all)

	if block == nil {
		console.Line("no active block")

		return
	}

	console.Format(
		"Active block: %s - %s (%d entries)\n",
		block.start.Format("15:04"),
		block.end.Format("15:04"),
		len(block.entries),
	)
	var totalCost float64

	for _, ts := range block.entries {
		totalCost += pricing.EntryCost(
			pricing.NormalizeModel(ts.Entry.Model),
			ts.Entry,
		)
	}

	console.Format(
		"Cost: $%.2f / $140.00  (%.0f%%)\n",
		totalCost,
		(totalCost/140)*100,
	)
}
