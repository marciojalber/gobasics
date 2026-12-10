// Package config provides lang definition for the application.
package config

var (
	// Language of the application instance.
	lang string = "en"
)

// Returns whether some language is supported or not.
func IsLangSupported(l string) bool {
	switch l {
	case "en", "pt-br":
		return true
	default:
		return false
	}
}

// Returns a lsit of supported languages.
func ListLangs(l string) []string {
	return []string{"en", "pt-br"}
}

// Define the language used in the application instance.
func SetLang(l string) bool {
	switch lang {
	case "en", "pt-br":
		lang = l
		return true
	default:
		return false
	}
}

// Returns the languahe used inm the application instance.
func GetLang() string {
	return lang
}
