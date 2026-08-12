package errors

// Error is a custom error type that implements the standard error interface
type Error string

// Error returns the string representation of the error
func (e Error) Error() string {
	return string(e)
}
