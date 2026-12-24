package integers64

import "strconv"

func Format(number int64) string {
	return strconv.FormatInt(number, 10)
}
