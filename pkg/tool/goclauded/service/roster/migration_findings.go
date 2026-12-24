package roster

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/types/finding"
	"sort"
)

func (s *Service) migrationFindings(x context.Context) ([]*finding.Finding, error) {
	unkeyed, e := s.store.CountUnkeyedRows(x)

	if e != nil {
		return nil, e
	}

	tables := make([]string, 0, len(unkeyed))

	for table := range unkeyed {
		tables = append(tables, table)
	}

	sort.Strings(tables)
	var result []*finding.Finding

	for _, table := range tables {
		if unkeyed[table] == 0 {
			continue
		}

		result = append(
			result,
			finding.New(
				constant.MigrationIncomplete,
				table,
				fmt.Sprintf(
					"%d rows carry no session and fall back to callsign delivery: the backfill declined or has not run",
					unkeyed[table],
				),
				unkeyed[table],
			),
		)
	}

	return result, nil
}
