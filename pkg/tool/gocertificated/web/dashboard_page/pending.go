package dashboard_page

import "fmt"

func Pending(count int) string {
	return fmt.Sprintf("%d pending publication", count)
}
