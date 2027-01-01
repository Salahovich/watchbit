package lang

import (
	"strings"
	"sync"

	"golang.org/x/sys/windows"
)

// systemIsArabic is true when Windows shows its own texts in Arabic. The window sees the same language.
var systemIsArabic = sync.OnceValue(func() bool {
	languages, err := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	return err == nil && len(languages) > 0 && strings.HasPrefix(strings.ToLower(languages[0]), "ar")
})
