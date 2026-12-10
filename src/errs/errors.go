// Package errs provides customized errors to the application.
package errs

type ErrFieldValidation struct {
	Field string
}

func (err ErrFieldValidation) Error() {
}
