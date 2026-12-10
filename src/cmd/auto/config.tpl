// Package config provides lang definition for the application.
package config

const DefaultLang = "{{.defaultLang}}"
var (
	// Language of the application instance.
	lang string = DefaultLang
)

// Returns whether some language is supported or not.
func IsLangSupported(l string) bool {
	switch l {
	case {{.lngLst}}:
		return true
	default:
		return false
	}
}

// Returns a lsit of supported languages.
func ListLangs(l string) []string {
	return []string{ {{.lngLst}} }
}

// Define the language used in the application instance.
func SetLang(l string) {
	switch lang {
	case {{.lngLst}}:
		lang = l
	default:
	}
}

// Returns the languahe used inm the application instance.
func GetLang() string {
	return lang
}
