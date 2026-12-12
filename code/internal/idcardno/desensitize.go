package idcardno

import (
	"strings"

	"github.com/showa-93/go-mask"
)

func init() {
	mask.RegisterMaskStringFunc("idcardno", idcardnoMaskStringFunc)
}

func Desensitize(no string) string {
	maskValue, _ := mask.String("idcardno", no)
	return maskValue
}

func idcardnoMaskStringFunc(_ string, value string) (string, error) {
	var builder strings.Builder
	for i := 0; i < len(value); i++ {
		if i == 0 || i == len(value)-1 {
			builder.WriteString(string(value[i]))
			continue
		}
		builder.WriteString("*")
	}

	return builder.String(), nil
}
