package memory_page

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gomemoryd/types/token_summary"
)

func (p *Page) TokenStrip(
	statistic *token_summary.Statistic,
	summary *token_summary.Summary,
) []string {
	if statistic == nil {
		return nil
	}

	return []string{
		fmt.Sprintf("block %d", statistic.Block),
		fmt.Sprintf("description %d", statistic.Description),
		fmt.Sprintf(
			"heavier than %d%% of memories",
			summary.BlockRank(statistic.Block),
		),
		reachText(p.view.Memory),
	}
}
