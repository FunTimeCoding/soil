package log_check

import (
	"fmt"
	prometheusConstant "github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/prometheus/common/model"
	"regexp"
	"strings"
	"time"
)

func countQuery(
	containers []string,
	since time.Duration,
) string {
	quoted := make([]string, 0, len(containers))

	for _, c := range containers {
		quoted = append(quoted, regexp.QuoteMeta(c))
	}

	return fmt.Sprintf(
		"sum by (%s, %s) (count_over_time({%s=~%q}[%s]))",
		prometheusConstant.ContainerLabel,
		prometheusConstant.NamespaceLabel,
		prometheusConstant.ContainerLabel,
		strings.Join(quoted, "|"),
		model.Duration(since),
	)
}
