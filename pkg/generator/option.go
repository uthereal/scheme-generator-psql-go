package generator

// Options configures SQL DDL parsing and Go model generation.
type Options struct {
	// PackageName is the Go package name declared in generated files.
	PackageName string
	// OutputDir is the destination directory where generated files are
	// written.
	OutputDir string
}
