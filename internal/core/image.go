package core

// ConvertOptions holds parameters for image conversion
type ConvertOptions struct {
	TargetSize   int64  // in bytes (for JPEG only)
	MinQuality   int    // 1–100 (for JPEG only)
	Step         int    // quality search step
	MaxWidth     int    // 0 means no limit
	MaxHeight    int    // 0 means no limit
	OutputFormat string // "jpeg" or "png"
}

// ConvertResult contains the outcome of a conversion
type ConvertResult struct {
	OutputPath string // path to the saved file
	Quality    int    // for JPEG, 0 for PNG
	FinalSize  int64  // resulting file size in bytes
}
