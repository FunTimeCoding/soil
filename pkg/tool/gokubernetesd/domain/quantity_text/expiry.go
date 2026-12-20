package quantity_text

import (
	"fmt"
	"time"
)

func Expiry(expiryTime string) string {
	if expiryTime == "" {
		return ""
	}

	t, e := time.Parse(time.RFC3339, expiryTime)

	if e != nil {
		return ""
	}

	days := int(time.Until(t).Hours() / 24)

	if days < 0 {
		return fmt.Sprintf("expired %dd ago", -days)
	}

	return fmt.Sprintf("%dd", days)
}
