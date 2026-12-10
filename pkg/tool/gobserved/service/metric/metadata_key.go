package metric

import "strings"

func metadataKey(
	job string,
	namespace string,
	metric string,
) string {
	return strings.Join([]string{job, namespace, metric}, "\n")
}
