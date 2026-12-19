package absent

import "fmt"

func (e *Absent) Error() string {
	return fmt.Sprintf("absent: %s", e.cause)
}
