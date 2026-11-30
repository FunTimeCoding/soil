package model_context

import (
	"fmt"
	"github.com/disgoorg/snowflake/v2"
)

func parseIdentifier(
	name string,
	value string,
) (snowflake.ID, error) {
	result, e := snowflake.Parse(value)

	if e != nil || result == 0 {
		return 0, fmt.Errorf("%s is not a Discord identifier: %q", name, value)
	}

	return result, nil
}
