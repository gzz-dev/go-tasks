package utils

import "strconv"

func ParseInt64(s string) (i int64, err error) {
	return strconv.ParseInt(s, 10, 64)
}
