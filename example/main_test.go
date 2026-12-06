package example_test

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/uthereal/scheme-runtime-psql-go/pkg/testutil"
)

// pgContainer maintains the shared PostgreSQL container for integration tests.
var pgContainer *testutil.PostgresContainer

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

// run manages container setup, template DB initialization, test execution, and
// teardown so deferred cleanups always execute before os.Exit.
func run(m *testing.M) int {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	logger := slog.Default()

	var err error
	pgContainer, err = testutil.StartPostgresContainer(ctx)
	if err != nil {
		logger.ErrorContext(
			ctx, "Failed to start Postgres container.", slog.Any("error", err),
		)
		return 1
	}
	defer func() {
		ctxStop, cancelStop := context.WithTimeout(
			context.WithoutCancel(ctx), 30*time.Second,
		)
		defer cancelStop()
		err = testutil.StopPostgresContainer(ctxStop, pgContainer)
		if err != nil {
			logger.WarnContext(
				ctxStop, "Failed to stop Postgres container.",
				slog.Any("error", err),
			)
		}
	}()

	mFiles, err := filepath.Glob("migrations/*.sql")
	if err != nil {
		logger.ErrorContext(
			ctx, "Failed to list migration files.", slog.Any("error", err),
		)
		return 1
	}
	slices.Sort(mFiles)

	var cleanLines []string
	for _, f := range mFiles {
		raw, err := os.ReadFile(f)
		if err != nil {
			logger.ErrorContext(
				ctx, "Failed to read migration file.",
				slog.Any("error", err), slog.String("file", f),
			)
			return 1
		}
		for line := range strings.Lines(string(raw)) {
			trimmed := strings.TrimLeft(line, " \t\r\n")
			upper := strings.ToUpper(trimmed)
			if strings.HasPrefix(upper, "CREATE DATABASE") ||
				strings.HasPrefix(upper, "ALTER DATABASE") {
				continue
			}
			cleanLines = append(cleanLines, strings.TrimRight(line, "\r\n"))
		}
	}

	cleanDDL := strings.Join(cleanLines, "\n")
	err = pgContainer.SetupTemplateDB(ctx, "example_template", cleanDDL)
	if err != nil {
		logger.ErrorContext(
			ctx, "Failed to setup template DB.", slog.Any("error", err),
		)
		return 1
	}

	return m.Run()
}
