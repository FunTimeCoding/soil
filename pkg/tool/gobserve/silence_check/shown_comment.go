package silence_check

import (
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"strings"
)

func shownComment(v string) bool {
	return v != "" &&
		v != prometheusConstant.NoComment &&
		strings.TrimSpace(strings.ToLower(v)) != "ack" &&
		!strings.HasPrefix(v, "ACK! This alert was acknowledged using karma on ")
}
