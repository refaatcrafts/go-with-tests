package iteration

import (
	"go-with-tests/integers"
	"strings"
)

func Repeat(character string) string {
	var repeated strings.Builder
	for i := 0; i < 5; i++ {
		repeated.WriteString(character)
	}
	integers.Add(1, 2)

	return repeated.String()
}
