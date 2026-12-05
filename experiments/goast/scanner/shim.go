package scanner

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/podhmo/gom/rt"
)

func scannerPanicSize(fileSize, srcSize int64) struct{} {
	panic(fmt.Sprintf("file size (%d) does not match src len (%d)", fileSize, srcSize))
}

func stripCr(s string, comment bool) string {
	b := []byte(s)
	c := make([]byte, len(b))
	i := 0
	for j, ch := range b {
		if ch != '\r' || comment && i > len("/*") && c[i-1] == '*' && j+1 < len(b) && b[j+1] == '/' {
			c[i] = ch
			i++
		}
	}
	return string(c[:i])
}

func lastIndexByte(s string, b byte) int64 { return int64(strings.LastIndexByte(s, b)) }

func parseUint10(s string) rt.Tuple2[int64, bool] {
	n, err := strconv.ParseUint(s, 10, 0)
	return rt.Tuple2[int64, bool]{V0: int64(n), V1: err == nil}
}
