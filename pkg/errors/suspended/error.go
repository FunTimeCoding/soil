package suspended

import "fmt"

func (e *Suspended) Error() string {
	return fmt.Sprintf("host suspended: %s", e.cause)
}
