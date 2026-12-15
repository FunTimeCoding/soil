package model_context

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/types/power_change"
)

func recordClause(c *power_change.Change) string {
	if c.Recorded != "" {
		return fmt.Sprintf("; netbox status %s", c.Recorded)
	}

	if c.RecordFailure != "" {
		return fmt.Sprintf("; netbox status not recorded: %s", c.RecordFailure)
	}

	return ""
}
