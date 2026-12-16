package face

import "context"

type InventoryMarkup interface {
	AnsibleInventoryMarkup(
		x context.Context,
		field string,
		site string,
		tenant string,
	) (string, error)
}
