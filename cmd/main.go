// Package main provides the scheme-generator-psql-go CLI entrypoint.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/uthereal/scheme-generator-psql-go/pkg/generator"
)

// main is the entry point for the scheme generator CLI application.
func main() {
	ctx := context.Background()
	err := run(ctx, os.Args[1:], os.Stderr)
	if err != nil {
		logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
		logger.ErrorContext(
			ctx, "Failed to generate code.", slog.Any("error", err),
		)
		os.Exit(1)
	}
}

// run parses CLI flags, validates the input directory, and invokes the
// generator, writing status logs to stderr.
func run(ctx context.Context, args []string, stderr io.Writer) error {
	var inputDir string
	var pkgName string
	var outDir string

	flagSet := flag.NewFlagSet("scheme-generator-psql-go", flag.ContinueOnError)
	flagSet.SetOutput(stderr)
	flagSet.StringVar(&inputDir, "dir", "", "Input folder of SQL files")
	flagSet.StringVar(&pkgName, "package", "", "Go package name for output")
	flagSet.StringVar(&outDir, "output", "", "Output directory")

	err := flagSet.Parse(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return fmt.Errorf("failed to parse flags -> %w", err)
	}

	if flagSet.NArg() > 0 || inputDir == "" || pkgName == "" || outDir == "" {
		return errors.New("invalid CLI arguments")
	}

	info, err := os.Stat(inputDir)
	if err != nil {
		return fmt.Errorf("failed to stat input directory -> %w", err)
	}
	if !info.IsDir() {
		return errors.New("input path is not a directory")
	}

	fSys := os.DirFS(inputDir)
	genOpts := generator.Options{
		PackageName: pkgName,
		OutputDir:   outDir,
	}
	err = generator.Run(fSys, genOpts)
	if err != nil {
		return fmt.Errorf("failed to generate code -> %w", err)
	}

	logger := slog.New(slog.NewTextHandler(stderr, nil))
	logger.InfoContext(
		ctx, "Successfully generated code for package.",
		slog.String("package", pkgName),
	)
	return nil
}
