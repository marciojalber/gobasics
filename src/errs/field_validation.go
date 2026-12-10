// Package errs provides customized errors to the application.
package errs

import (
	"github.com/marciojalber/gobasics/config"
)

// Errors for field validation.
type ErrFieldValidation struct {
	Field string
}

// Implements the Error interface for ErrFieldValidation with i18n applied.
func (err *ErrFieldValidation) Error() string {
	enMsg := "Invalid field '" + err.Field + "'."
	switch config.GetLang() {
	case "en":
		return enMsg
	case "pt-br":
		return "Campo inválido '" + err.Field + "'."
	case "es":
		return "Campo no válido '" + err.Field + "'."
	default:
		return enMsg
	}
}
