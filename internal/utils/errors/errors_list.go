package errors

const (
	// ErrInvalidFormat indicates that the input file format is not supported
	ErrInvalidFormat = Error("unsupported file format")

	// ErrFileTooLarge indicates that even with minimum quality, the output file exceeds the target size
	ErrFileTooLarge = Error("image too large even with minimum quality")

	// ErrReadFile indicates a failure to read the input file
	ErrReadFile = Error("cannot read file")

	// ErrWriteFile indicates a failure to write the output file
	ErrWriteFile = Error("cannot write file")
)
