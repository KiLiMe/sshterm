//go:build !windows

package i18n

import (
	"os"
	"strings"
)

// SystemLang reads the locale from the environment, Chinese for a zh_*
// locale and English for the rest.
func SystemLang() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(key); strings.HasPrefix(v, "zh") {
			return "zh"
		}
	}
	return "en"
}
