package mock_drainer

import (
	"context"
	"fmt"
)

func (d *MockDrainer) Start(x context.Context) {
	*d.Log = append(*d.Log, fmt.Sprintf("start:%s", d.Tag))
}
