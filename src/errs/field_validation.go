// Package errs provides customized errors to the application.
package errs

import "fmt"

// Errors for field validation.
type ErrFieldValidation struct {
	Field string
	Msg   string
}

// Create a new instance for ErrFieldValidation and sets its field and error message.
func (err *ErrFieldValidation) NewErrFieldValidation(f, s string) *ErrFieldValidation {
	err.Field = f
	err.Msg = s
	return err
}

// Implements the Error interface for ErrFieldValidation with i18n applied.
func (err *ErrFieldValidation) Error() string {
	return fmt.Sprintf("Field [%s] invalid: %s.", err.Field, err.Msg)
}
