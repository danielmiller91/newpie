package gateway

import (
	"strings"

	"github.com/yetone/magpie/internal/lazyre"
)

var contextTagRe = lazyre.New(`^<acp tokens="[0-9]+(?:\.[0-9])?K?" type="[^"<>\n]*"(?: time="[0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2}")?>m[0-9]{4,}</acp>\n?`)

func withoutContextTag(s string) string {
	if !strings.HasPrefix(s, "<acp ") {
		return s
	}
	if loc := contextTagRe.Regexp().FindStringIndex(s); loc != nil {
		return s[loc[1]:]
	}
	return s
}
